package tenants

import (
	"context"
	"errors"
	"testing"

	rolesDomain "github.com/alisonsandrade/go-start-project/internal/roles/domain"
	"github.com/alisonsandrade/go-start-project/internal/tenants/domain"
	"github.com/alisonsandrade/go-start-project/pkg/pagination"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mockRepository struct{ mock.Mock }

type mockTxManager struct{}

func (m *mockTxManager) DoInTx(ctx context.Context, fn func(ctxTx context.Context) error) error {
	return fn(ctx)
}

type mockPermissionRepository struct{ mock.Mock }

func (m *mockPermissionRepository) List(ctx context.Context) ([]rolesDomain.Permission, error) {
	args := m.Called(ctx)
	if perms := args.Get(0); perms != nil {
		return perms.([]rolesDomain.Permission), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockPermissionRepository) GetByIDs(ctx context.Context, ids []uuid.UUID) ([]rolesDomain.Permission, error) {
	args := m.Called(ctx, ids)
	if perms := args.Get(0); perms != nil {
		return perms.([]rolesDomain.Permission), args.Error(1)
	}
	return nil, args.Error(1)
}

type mockRoleRepository struct{ mock.Mock }

func (m *mockRoleRepository) Create(ctx context.Context, role *rolesDomain.RoleEntity) error {
	return m.Called(ctx, role).Error(0)
}

func (m *mockRoleRepository) GetByID(ctx context.Context, id uuid.UUID) (*rolesDomain.RoleEntity, error) {
	args := m.Called(ctx, id)
	if role := args.Get(0); role != nil {
		return role.(*rolesDomain.RoleEntity), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockRoleRepository) GetByName(ctx context.Context, name string) (*rolesDomain.RoleEntity, error) {
	args := m.Called(ctx, name)
	if role := args.Get(0); role != nil {
		return role.(*rolesDomain.RoleEntity), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockRoleRepository) List(ctx context.Context, limit, offset int) ([]rolesDomain.RoleEntity, int64, error) {
	args := m.Called(ctx, limit, offset)
	var roles []rolesDomain.RoleEntity
	if value := args.Get(0); value != nil {
		roles = value.([]rolesDomain.RoleEntity)
	}
	return roles, args.Get(1).(int64), args.Error(2)
}

func (m *mockRoleRepository) Update(ctx context.Context, role *rolesDomain.RoleEntity) error {
	return m.Called(ctx, role).Error(0)
}

func (m *mockRoleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}

func (m *mockRoleRepository) RoleHasPermission(ctx context.Context, roleID uuid.UUID, code rolesDomain.PermissionCode) (bool, error) {
	args := m.Called(ctx, roleID, code)
	return args.Bool(0), args.Error(1)
}

func (m *mockRoleRepository) CountPermissionsByIDs(ctx context.Context, ids []uuid.UUID) (int64, error) {
	args := m.Called(ctx, ids)
	return args.Get(0).(int64), args.Error(1)
}

func (m *mockRoleRepository) ReplacePermissions(ctx context.Context, roleID uuid.UUID, permissionIDs []uuid.UUID) error {
	return m.Called(ctx, roleID, permissionIDs).Error(0)
}

func (m *mockRepository) Create(ctx context.Context, tenant *domain.Tenant) error {
	return m.Called(ctx, tenant).Error(0)
}

func (m *mockRepository) Update(ctx context.Context, tenant *domain.Tenant) error {
	return m.Called(ctx, tenant).Error(0)
}

func (m *mockRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}

func (m *mockRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Tenant, error) {
	args := m.Called(ctx, id)
	if tenant := args.Get(0); tenant != nil {
		return tenant.(*domain.Tenant), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockRepository) FindByDocument(ctx context.Context, document string) (*domain.Tenant, error) {
	args := m.Called(ctx, document)
	if tenant := args.Get(0); tenant != nil {
		return tenant.(*domain.Tenant), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *mockRepository) List(ctx context.Context, limit, offset int) ([]domain.Tenant, int64, error) {
	args := m.Called(ctx, limit, offset)
	var tenants []domain.Tenant
	if value := args.Get(0); value != nil {
		tenants = value.([]domain.Tenant)
	}
	return tenants, args.Get(1).(int64), args.Error(2)
}

func TestServiceCreate(t *testing.T) {
	ctx := context.Background()

	t.Run("creates a tenant", func(t *testing.T) {
		repo := new(mockRepository)
		roleRepo := new(mockRoleRepository)
		permissionRepo := new(mockPermissionRepository)
		tx := new(mockTxManager)
		permissionRepo.On("List", ctx).Return([]rolesDomain.Permission{{Code: string(rolesDomain.PermissionReadUser)}}, nil).Once()
		roleRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.RoleEntity")).Return(nil).Twice()
		repo.On("FindByDocument", ctx, "123456789").Return(nil, nil).Once()
		repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Tenant")).Return(nil).Once()

		result, err := NewService(repo, roleRepo, permissionRepo, tx).Create(ctx, domain.CreateTenantRequest{
			Name:     "Example Ltda",
			Document: "123.456.789",
			Settings: []byte(`{"locale":"pt-BR"}`),
		})

		require.NoError(t, err)
		assert.Equal(t, "123456789", result.Document)
		assert.JSONEq(t, `{"locale":"pt-BR"}`, string(result.Settings))
		repo.AssertExpectations(t)
		roleRepo.AssertExpectations(t)
		permissionRepo.AssertExpectations(t)
	})

	t.Run("rejects a duplicate document", func(t *testing.T) {
		repo := new(mockRepository)
		existing := &domain.Tenant{Document: "123456789"}
		repo.On("FindByDocument", ctx, "123456789").Return(existing, nil).Once()

		result, err := NewService(repo, new(mockRoleRepository), new(mockPermissionRepository), new(mockTxManager)).Create(ctx, domain.CreateTenantRequest{
			Name: "Example Ltda", Document: "123.456.789",
		})

		assert.Nil(t, result)
		assert.ErrorIs(t, err, ErrAlreadyExists)
		repo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("propagates repository errors", func(t *testing.T) {
		repo := new(mockRepository)
		repo.On("FindByDocument", ctx, "123456789").Return(nil, errors.New("database down")).Once()

		_, err := NewService(repo, new(mockRoleRepository), new(mockPermissionRepository), new(mockTxManager)).Create(ctx, domain.CreateTenantRequest{
			Name: "Example Ltda", Document: "123.456.789",
		})

		assert.EqualError(t, err, "database down")
	})
}

func TestServiceFindByID(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	repo := new(mockRepository)
	repo.On("FindByID", ctx, id).Return(nil, nil).Once()

	result, err := NewService(repo, new(mockRoleRepository), new(mockPermissionRepository), new(mockTxManager)).FindByID(ctx, id)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestServiceUpdate(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	tenant := &domain.Tenant{Document: "123456789", Name: "Old Name"}
	repo := new(mockRepository)
	repo.On("FindByID", ctx, id).Return(tenant, nil).Once()
	repo.On("Update", ctx, tenant).Return(nil).Once()

	result, err := NewService(repo, new(mockRoleRepository), new(mockPermissionRepository), new(mockTxManager)).Update(ctx, id, domain.UpdateTenantRequest{
		Name:     stringPointer("New Name"),
		Settings: []byte(`{"locale":"pt-BR"}`),
	})

	require.NoError(t, err)
	assert.Equal(t, "New Name", result.Name)
	assert.JSONEq(t, `{"locale":"pt-BR"}`, string(result.Settings))
	repo.AssertExpectations(t)
}

func TestServiceList(t *testing.T) {
	ctx := context.Background()
	params := pagination.Params{Page: 2, Limit: 2}
	repo := new(mockRepository)
	repo.On("List", ctx, params.Limit, params.Offset()).Return([]domain.Tenant{{Name: "Example"}}, int64(5), nil).Once()

	result, err := NewService(repo, new(mockRoleRepository), new(mockPermissionRepository), new(mockTxManager)).List(ctx, params)

	require.NoError(t, err)
	assert.Len(t, result.Data, 1)
	assert.Equal(t, 2, result.Meta.CurrentPage)
	assert.Equal(t, int64(5), result.Meta.TotalItems)
	assert.Equal(t, 3, result.Meta.TotalPages)
}

func TestServiceDelete(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	repo := new(mockRepository)
	repo.On("FindByID", ctx, id).Return(&domain.Tenant{Document: "123456789"}, nil).Once()
	repo.On("Delete", ctx, id).Return(nil).Once()

	err := NewService(repo, new(mockRoleRepository), new(mockPermissionRepository), new(mockTxManager)).Delete(ctx, id)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func stringPointer(value string) *string {
	return &value
}
