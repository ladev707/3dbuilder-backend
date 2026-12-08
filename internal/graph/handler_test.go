package graph

import (
	"context"
	"errors"
	"testing"

	"github.com/ladev707/3dbuilder-backend/internal/apperr"
	authmiddleware "github.com/ladev707/3dbuilder-backend/internal/modules/auth/middleware"
	authmodel "github.com/ladev707/3dbuilder-backend/internal/modules/auth/models"
	authservice "github.com/ladev707/3dbuilder-backend/internal/modules/auth/service"
)

func TestHasPermissionChecksGateAndPermission(t *testing.T) {
	next := func(context.Context) (any, error) { return "ok", nil }
	withClaims := func(gate authmodel.Gate, permissions ...string) context.Context {
		return authmiddleware.ContextWithClaims(context.Background(), &authservice.Claims{
			Gate:        gate,
			Permissions: permissions,
		})
	}

	tests := []struct {
		name       string
		ctx        context.Context
		permission string
		gate       string
		wantKind   apperr.Kind
	}{
		{"allowed", withClaims(authmodel.GateCustomer, "workspaces.own.read"), "workspaces.own.read", "customer", ""},
		{"no claims", context.Background(), "users.read", "user", apperr.Unauthenticated},
		{"wrong gate with same permission name", withClaims(authmodel.GateCustomer, "users.read"), "users.read", "user", apperr.Forbidden},
		{"missing permission", withClaims(authmodel.GateUser), "users.read", "user", apperr.Forbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := hasPermission(tt.ctx, nil, next, tt.permission, tt.gate)
			if tt.wantKind == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			var appErr *apperr.Error
			if !errors.As(err, &appErr) || appErr.Kind != tt.wantKind {
				t.Fatalf("error = %v, want kind %s", err, tt.wantKind)
			}
		})
	}
}
