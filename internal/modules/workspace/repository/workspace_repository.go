// Package workspacerepository is the only place that runs SQL against the
// workspace table. It follows the same patterns as userrepository and
// customerrepository: COALESCE updates, NULL-able filters, and soft deletes.
package workspacerepository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ladev707/3dbuilder-backend/internal/database"
	workspacemodel "github.com/ladev707/3dbuilder-backend/internal/modules/workspace/models"
)

// Sentinel errors returned by the repository and mapped by the service.
var (
	ErrWorkspaceNotFound = errors.New("workspace not found")
	// ErrCustomerNotFound means the customer_id passed to Create is missing
	// from customers (FK violation).
	ErrCustomerNotFound = errors.New("customer not found")
)

// workspaceColumns must stay in the same order as the Scan in scanWorkspace.
const workspaceColumns = `id, customer_id, name, properties, settings, customization, position, is_active, created_at, updated_at`

// Repository stores workspaces in Postgres.
type Repository struct {
	db *pgxpool.Pool
}

// New creates a Repository that uses the shared connection pool.
func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// List returns one page of non-deleted workspaces matching params.Filter,
// plus the total number of matches.
func (r *Repository) List(ctx context.Context, params workspacemodel.ListWorkspacesParams) ([]workspacemodel.Workspace, int, error) {
	search := database.ContainsPattern(params.Filter.Search)
	const where = `
		WHERE deleted_at IS NULL
		  AND ($1::uuid IS NULL OR customer_id = $1)
		  AND ($2::text IS NULL OR name ILIKE $2)
		  AND ($3::boolean IS NULL OR is_active = $3)`

	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM workspace`+where,
		params.Filter.CustomerID, search, params.Filter.IsActive).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx, `SELECT `+workspaceColumns+` FROM workspace`+where+`
		ORDER BY position ASC, created_at DESC, id
		LIMIT $4 OFFSET $5`,
		params.Filter.CustomerID, search, params.Filter.IsActive, params.Limit, params.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	workspaces := []workspacemodel.Workspace{}
	for rows.Next() {
		workspace, err := scanWorkspace(rows)
		if err != nil {
			return nil, 0, err
		}
		workspaces = append(workspaces, workspace)
	}
	return workspaces, total, rows.Err()
}

// FindByID returns a non-deleted workspace, or ErrWorkspaceNotFound.
func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (workspacemodel.Workspace, error) {
	row := r.db.QueryRow(ctx, `SELECT `+workspaceColumns+` FROM workspace WHERE id = $1 AND deleted_at IS NULL`, id)
	return scanWorkspace(row)
}

// Create inserts a workspace and returns the stored row.
func (r *Repository) Create(ctx context.Context, workspace workspacemodel.Workspace) (workspacemodel.Workspace, error) {
	workspace, err := scanWorkspace(r.db.QueryRow(ctx, `
		INSERT INTO workspace (customer_id, name, properties, settings, customization, position, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING `+workspaceColumns,
		workspace.CustomerID,
		workspace.Name,
		workspace.Properties,
		workspace.Settings,
		workspace.Customization,
		workspace.Position,
		workspace.IsActive,
	))
	return workspace, err
}

// Update applies the non-nil / set fields of changes (COALESCE keeps the
// current value when a scalar parameter is NULL). JSON fields use a CASE
// so an explicit empty object can replace the previous value.
func (r *Repository) Update(ctx context.Context, id uuid.UUID, changes workspacemodel.WorkspaceChanges) (workspacemodel.Workspace, error) {
	workspace, err := scanWorkspace(r.db.QueryRow(ctx, `
		UPDATE workspace SET
			name = COALESCE($2, name),
			properties = CASE WHEN $3::boolean THEN $4 ELSE properties END,
			settings = CASE WHEN $5::boolean THEN $6 ELSE settings END,
			customization = CASE WHEN $7::boolean THEN $8 ELSE customization END,
			position = COALESCE($9, position),
			is_active = COALESCE($10, is_active),
			updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING `+workspaceColumns,
		id,
		changes.Name,
		changes.PropertiesSet,
		changes.Properties,
		changes.SettingsSet,
		changes.Settings,
		changes.CustomizationSet,
		changes.Customization,
		changes.Position,
		changes.IsActive,
	))
	return workspace, err
}

// Delete soft-deletes the workspace (sets deleted_at) and marks it inactive.
func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE workspace SET deleted_at = NOW(), is_active = FALSE, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrWorkspaceNotFound
	}
	return nil
}

// scanWorkspace reads one row in workspaceColumns order and translates
// "no rows" and foreign-key violations into repository errors.
func scanWorkspace(row pgx.Row) (workspacemodel.Workspace, error) {
	var workspace workspacemodel.Workspace
	err := row.Scan(
		&workspace.ID,
		&workspace.CustomerID,
		&workspace.Name,
		&workspace.Properties,
		&workspace.Settings,
		&workspace.Customization,
		&workspace.Position,
		&workspace.IsActive,
		&workspace.CreatedAt,
		&workspace.UpdatedAt,
	)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return workspacemodel.Workspace{}, ErrWorkspaceNotFound
	case database.IsForeignKeyViolation(err):
		return workspacemodel.Workspace{}, ErrCustomerNotFound
	}
	return workspace, err
}
