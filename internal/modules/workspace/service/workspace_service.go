// Package workspaceservice contains the business rules for managing
// workspaces: name validation, pagination limits, and translating
// repository errors into client-safe errors.
package workspaceservice

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/ladev707/3dbuilder-backend/internal/apperr"
	workspacemodel "github.com/ladev707/3dbuilder-backend/internal/modules/workspace/models"
	workspacerepository "github.com/ladev707/3dbuilder-backend/internal/modules/workspace/repository"
)

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
	DefaultName     = "Personal Workspace"
	MaxNameLength   = 255
)

// Repository is the storage the service needs. Declaring it here lets tests
// pass a fake implementation instead of Postgres.
type Repository interface {
	List(context.Context, workspacemodel.ListWorkspacesParams) ([]workspacemodel.Workspace, int, error)
	FindByID(context.Context, uuid.UUID) (workspacemodel.Workspace, error)
	Create(context.Context, workspacemodel.Workspace) (workspacemodel.Workspace, error)
	Update(context.Context, uuid.UUID, workspacemodel.WorkspaceChanges) (workspacemodel.Workspace, error)
	Delete(context.Context, uuid.UUID) error
}

// Service implements workspace CRUD use cases.
type Service struct {
	repository Repository
}

// New creates a Service backed by repository.
func New(repository Repository) *Service {
	return &Service{repository: repository}
}

// List returns one page of workspaces, applying the default and maximum page size.
func (s *Service) List(ctx context.Context, params workspacemodel.ListWorkspacesParams) (workspacemodel.WorkspacePage, error) {
	if params.Limit <= 0 {
		params.Limit = DefaultPageSize
	}
	if params.Limit > MaxPageSize {
		return workspacemodel.WorkspacePage{}, apperr.New(apperr.InvalidInput, "limit must not exceed 100")
	}
	if params.Offset < 0 {
		return workspacemodel.WorkspacePage{}, apperr.New(apperr.InvalidInput, "offset must not be negative")
	}
	workspaces, total, err := s.repository.List(ctx, params)
	if err != nil {
		return workspacemodel.WorkspacePage{}, err
	}
	return workspacemodel.WorkspacePage{Items: workspaces, TotalCount: total}, nil
}

// Get returns one workspace, or an apperr NotFound error.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (workspacemodel.Workspace, error) {
	workspace, err := s.repository.FindByID(ctx, id)
	return workspace, mapError(err)
}

// Create validates the input and stores a new workspace.
func (s *Service) Create(ctx context.Context, input workspacemodel.CreateWorkspaceInput) (workspacemodel.Workspace, error) {
	name := DefaultName
	if input.Name != nil {
		name = strings.TrimSpace(*input.Name)
	}
	if err := validateName(name); err != nil {
		return workspacemodel.Workspace{}, err
	}

	workspace := workspacemodel.Workspace{
		CustomerID:    input.CustomerID,
		Name:          name,
		Properties:    input.Properties,
		Settings:      input.Settings,
		Customization: input.Customization,
		Position:      0,
		IsActive:      input.IsActive == nil || *input.IsActive,
	}
	if input.Position != nil {
		workspace.Position = *input.Position
	}

	workspace, err := s.repository.Create(ctx, workspace)
	return workspace, mapError(err)
}

// Update applies a partial update: only provided fields are validated and
// changed. An input with no fields is rejected.
func (s *Service) Update(ctx context.Context, id uuid.UUID, input workspacemodel.UpdateWorkspaceInput) (workspacemodel.Workspace, error) {
	changes := workspacemodel.WorkspaceChanges{
		Position: input.Position,
		IsActive: input.IsActive,
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if err := validateName(name); err != nil {
			return workspacemodel.Workspace{}, err
		}
		changes.Name = &name
	}
	// GraphQL Map fields arrive as nil when omitted. The resolver sets the
	// *Set flags when the client actually sent the field (including null /
	// empty object). Here we accept non-nil maps as "set".
	if input.Properties != nil {
		changes.Properties = input.Properties
		changes.PropertiesSet = true
	}
	if input.Settings != nil {
		changes.Settings = input.Settings
		changes.SettingsSet = true
	}
	if input.Customization != nil {
		changes.Customization = input.Customization
		changes.CustomizationSet = true
	}

	if changes.Name == nil &&
		!changes.PropertiesSet &&
		!changes.SettingsSet &&
		!changes.CustomizationSet &&
		changes.Position == nil &&
		changes.IsActive == nil {
		return workspacemodel.Workspace{}, apperr.New(apperr.InvalidInput, "at least one field must be provided")
	}

	workspace, err := s.repository.Update(ctx, id, changes)
	return workspace, mapError(err)
}

// Delete soft-deletes a workspace.
func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return mapError(s.repository.Delete(ctx, id))
}

// GetOwned returns a workspace only when customerID owns it. Someone else's
// workspace is reported as NotFound so its existence is not revealed.
func (s *Service) GetOwned(ctx context.Context, customerID, id uuid.UUID) (workspacemodel.Workspace, error) {
	workspace, err := s.Get(ctx, id)
	if err != nil {
		return workspacemodel.Workspace{}, err
	}
	if workspace.CustomerID != customerID {
		return workspacemodel.Workspace{}, apperr.New(apperr.NotFound, "workspace not found")
	}
	return workspace, nil
}

// UpdateOwned updates a workspace only when customerID owns it.
func (s *Service) UpdateOwned(ctx context.Context, customerID, id uuid.UUID, input workspacemodel.UpdateWorkspaceInput) (workspacemodel.Workspace, error) {
	if _, err := s.GetOwned(ctx, customerID, id); err != nil {
		return workspacemodel.Workspace{}, err
	}
	return s.Update(ctx, id, input)
}

// DeleteOwned soft-deletes a workspace only when customerID owns it.
func (s *Service) DeleteOwned(ctx context.Context, customerID, id uuid.UUID) error {
	if _, err := s.GetOwned(ctx, customerID, id); err != nil {
		return err
	}
	return s.Delete(ctx, id)
}

func validateName(name string) error {
	if name == "" {
		return apperr.New(apperr.InvalidInput, "name must not be empty")
	}
	if utf8.RuneCountInString(name) > MaxNameLength {
		return apperr.New(apperr.InvalidInput, "name must be at most 255 characters")
	}
	return nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, workspacerepository.ErrWorkspaceNotFound):
		return apperr.New(apperr.NotFound, "workspace not found")
	case errors.Is(err, workspacerepository.ErrCustomerNotFound):
		return apperr.New(apperr.NotFound, "customer not found")
	}
	return err
}
