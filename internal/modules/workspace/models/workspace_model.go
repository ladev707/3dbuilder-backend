// Package workspacemodel contains the plain data types of the workspace module.
//
// gqlgen binds the GraphQL types Workspace, WorkspacePage, WorkspaceFilter,
// CreateWorkspaceInput and UpdateWorkspaceInput to these structs by name
// through "autobind" in gqlgen.yml.
package workspacemodel

import (
	"time"

	"github.com/google/uuid"
)

// Workspace is a personal or named space owned by a storefront customer
// (a row in the workspace table).
type Workspace struct {
	ID            uuid.UUID      `json:"id"`
	CustomerID    uuid.UUID      `json:"customer_id"`
	Name          string         `json:"name"`
	Properties    map[string]any `json:"properties,omitempty"`
	Settings      map[string]any `json:"settings,omitempty"`
	Customization map[string]any `json:"customization,omitempty"`
	Position      int            `json:"position"`
	IsActive      bool           `json:"is_active"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     *time.Time     `json:"deleted_at,omitempty"`
}

// CreateWorkspaceInput is the data a client sends to create a workspace.
type CreateWorkspaceInput struct {
	CustomerID    uuid.UUID      `json:"customer_id"`
	Name          *string        `json:"name"`
	Properties    map[string]any `json:"properties"`
	Settings      map[string]any `json:"settings"`
	Customization map[string]any `json:"customization"`
	// Position defaults to 0 when nil.
	Position *int `json:"position"`
	// IsActive defaults to true when nil.
	IsActive *bool `json:"is_active"`
}

// CreateMyWorkspaceInput is what a storefront customer sends to create one of
// their own workspaces. The owner comes from the access token, never from
// the client.
type CreateMyWorkspaceInput struct {
	Name          *string        `json:"name"`
	Properties    map[string]any `json:"properties"`
	Settings      map[string]any `json:"settings"`
	Customization map[string]any `json:"customization"`
	Position      *int           `json:"position"`
}

// UpdateWorkspaceInput is the data a client sends to update a workspace.
// Nil pointer fields (and nil maps) are left unchanged.
type UpdateWorkspaceInput struct {
	Name          *string        `json:"name"`
	Properties    map[string]any `json:"properties"`
	Settings      map[string]any `json:"settings"`
	Customization map[string]any `json:"customization"`
	Position      *int           `json:"position"`
	IsActive      *bool          `json:"is_active"`
}

// WorkspaceChanges is the validated update the service hands to the repository.
// Nil fields are left unchanged. Map fields use a present flag so an empty
// object can be stored without being confused with "not provided".
type WorkspaceChanges struct {
	Name             *string
	Properties       map[string]any
	PropertiesSet    bool
	Settings         map[string]any
	SettingsSet      bool
	Customization    map[string]any
	CustomizationSet bool
	Position         *int
	IsActive         *bool
}

// WorkspaceFilter narrows a workspace list. Nil fields mean "do not filter".
type WorkspaceFilter struct {
	CustomerID *uuid.UUID `json:"customer_id"`
	// Search matches name, case-insensitively.
	Search   *string `json:"search"`
	IsActive *bool   `json:"is_active"`
}

// ListWorkspacesParams combines the filter with offset pagination.
type ListWorkspacesParams struct {
	Filter WorkspaceFilter
	Limit  int
	Offset int
}

// WorkspacePage is one page of workspaces plus the total number of matches.
type WorkspacePage struct {
	Items      []Workspace `json:"items"`
	TotalCount int         `json:"total_count"`
}
