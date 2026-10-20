// Package database config
package database

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/alisonsandrade/go-start-project/internal/config"
	"github.com/alisonsandrade/go-start-project/pkg/token"
	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var ErrTenantContextRequired = errors.New("o banco de dados acessado não pertence ao seu tenant_id")

type tenantAccessKey struct{}

type tenantAccess struct {
	tenantID uuid.UUID
	all      bool
}

func NewDatabase(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort, cfg.DBSSLMode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("falha ao conectar no banco de dados: %w", err)
	}

	log.Println("✅ Conexão com PostgreSQL estabelecida com sucesso!")

	return db, nil
}

// WithTenant restricts database operations to a trusted tenant identifier.
func WithTenant(ctx context.Context, tenantID uuid.UUID) (context.Context, error) {
	if tenantID == uuid.Nil {
		return nil, ErrTenantContextRequired
	}
	return context.WithValue(ctx, tenantAccessKey{}, tenantAccess{tenantID: tenantID}), nil
}

// WithAllTenants enables cross-tenant database operations for an authenticated super admin.
func WithAllTenants(ctx context.Context) (context.Context, error) {
	claims, ok := ctx.Value(token.ClaimsContextKey).(*token.CustomClaims)
	if !ok || claims == nil || !claims.IsSuperAdmin {
		return nil, errors.New("acesso a todos os tenants requer privilégios de super admin")
	}
	return context.WithValue(ctx, tenantAccessKey{}, tenantAccess{all: true}), nil
}

// TenantScope filters queries to the current tenant unless an authorized context
// explicitly enables cross-tenant access.
func TenantScope(ctx context.Context) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if access, ok := ctx.Value(tenantAccessKey{}).(tenantAccess); ok {
			if access.all {
				return db
			}
			if access.tenantID != uuid.Nil {
				return db.Where("tenant_id = ?", access.tenantID)
			}
		}

		claims, ok := ctx.Value(token.ClaimsContextKey).(*token.CustomClaims)
		if !ok || claims == nil || claims.TenantID == uuid.Nil {
			_ = db.AddError(ErrTenantContextRequired)
			return db
		}
		return db.Where("tenant_id = ?", claims.TenantID)
	}
}
