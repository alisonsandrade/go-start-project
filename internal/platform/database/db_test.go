package database

import (
	"context"
	"testing"

	"github.com/alisonsandrade/go-start-project/pkg/token"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type tenantScopeRecord struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey"`
	TenantID uuid.UUID `gorm:"type:uuid;not null"`
}

func TestTenantScopeRequiresTenantAndDoesNotImplicitlyBypassForSuperAdmin(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&tenantScopeRecord{}))

	firstTenantID := uuid.New()
	secondTenantID := uuid.New()
	require.NoError(t, db.Create(&[]tenantScopeRecord{
		{ID: uuid.New(), TenantID: firstTenantID},
		{ID: uuid.New(), TenantID: secondTenantID},
	}).Error)

	claims := &token.CustomClaims{TenantID: firstTenantID, IsSuperAdmin: true}
	ctx := context.WithValue(context.Background(), token.ClaimsContextKey, claims)

	var records []tenantScopeRecord
	err = db.WithContext(ctx).Scopes(TenantScope(ctx)).Find(&records).Error
	require.NoError(t, err)
	require.Len(t, records, 1)
	require.Equal(t, firstTenantID, records[0].TenantID)

	allTenantsCtx, err := WithAllTenants(ctx)
	require.NoError(t, err)
	records = nil
	err = db.WithContext(allTenantsCtx).Scopes(TenantScope(allTenantsCtx)).Find(&records).Error
	require.NoError(t, err)
	require.Len(t, records, 2)

	limitedCtx, err := WithTenant(allTenantsCtx, secondTenantID)
	require.NoError(t, err)
	records = nil
	err = db.WithContext(limitedCtx).Scopes(TenantScope(limitedCtx)).Find(&records).Error
	require.NoError(t, err)
	require.Len(t, records, 1)
	require.Equal(t, secondTenantID, records[0].TenantID)

	_, err = WithAllTenants(context.WithValue(
		context.Background(),
		token.ClaimsContextKey,
		&token.CustomClaims{TenantID: firstTenantID},
	))
	require.Error(t, err)
}

func TestTenantScopeFailsClosedWithoutTenantContext(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&tenantScopeRecord{}))
	require.NoError(t, db.Create(&tenantScopeRecord{
		ID:       uuid.New(),
		TenantID: uuid.New(),
	}).Error)

	var records []tenantScopeRecord
	err = db.WithContext(context.Background()).
		Scopes(TenantScope(context.Background())).
		Find(&records).Error

	require.ErrorIs(t, err, ErrTenantContextRequired)
	require.Empty(t, records)
}
