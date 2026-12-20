package e2e

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/alisonsandrade/go-start-project/internal/auth"
	authDomain "github.com/alisonsandrade/go-start-project/internal/auth/domain"
	"github.com/alisonsandrade/go-start-project/internal/config"
	"github.com/alisonsandrade/go-start-project/internal/roles"
	rolesDomain "github.com/alisonsandrade/go-start-project/internal/roles/domain"
	"github.com/alisonsandrade/go-start-project/internal/users"
	usersDomain "github.com/alisonsandrade/go-start-project/internal/users/domain"
	"github.com/alisonsandrade/go-start-project/pkg/token"
	"github.com/glebarez/sqlite"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type e2eEnv struct {
	db          *gorm.DB
	cfg         *config.Config
	router      *chi.Mux
	adminRole   *rolesDomain.RoleEntity
	userRole    *rolesDomain.RoleEntity
	permissions []rolesDomain.Permission
	admin       *usersDomain.User
	common      *usersDomain.User
	adminToken  string
	userToken   string
}

func setupE2EEnv(t *testing.T) *e2eEnv {
	t.Helper()

	dsn := "file:e2e_" + uuid.NewString() + "?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&rolesDomain.Permission{},
		&rolesDomain.RoleEntity{},
		&usersDomain.User{},
		&authDomain.RefreshToken{},
	))

	permissionCodes := []rolesDomain.PermissionCode{
		rolesDomain.PermissionReadUser,
		rolesDomain.PermissionCreateUser,
		rolesDomain.PermissionUpdateUser,
		rolesDomain.PermissionDeleteUser,
		rolesDomain.PermissionListUsers,
		rolesDomain.PermissionReadRole,
		rolesDomain.PermissionCreateRole,
		rolesDomain.PermissionUpdateRole,
		rolesDomain.PermissionDeleteRole,
		rolesDomain.PermissionAssignRolePermissions,
	}
	permissions := make([]rolesDomain.Permission, 0, len(permissionCodes))
	for _, code := range permissionCodes {
		permission := rolesDomain.Permission{Code: string(code)}
		require.NoError(t, db.Create(&permission).Error)
		permissions = append(permissions, permission)
	}

	adminRole := &rolesDomain.RoleEntity{
		Name:        "ADMIN",
		Description: "Global administrator",
		IsSystem:    true,
		Permissions: permissions,
	}
	userRole := &rolesDomain.RoleEntity{
		Name:        "USER",
		Description: "Default user without administrative read access",
		IsSystem:    true,
	}
	require.NoError(t, db.Create(adminRole).Error)
	require.NoError(t, db.Create(userRole).Error)

	admin, err := usersDomain.NewUser("Admin User", "admin@example.com", "StrongPass1", adminRole.ID)
	require.NoError(t, err)
	common, err := usersDomain.NewUser("Common User", "common@example.com", "StrongPass1", userRole.ID)
	require.NoError(t, err)
	require.NoError(t, db.Create(admin).Error)
	require.NoError(t, db.Create(common).Error)

	cfg := &config.Config{
		JWTSecret:          "single-tenant-e2e-test-secret",
		JWTExpirationHours: "1",
	}

	roleRepo := roles.NewRoleRepository(db)
	roleService := roles.NewRoleService(roleRepo)
	userRepo := users.NewUserRepository(db)
	userService := users.NewUserService(userRepo, roleRepo, nil)
	authUserRepo := auth.NewUserRepository(db)
	tokenRepo := auth.NewTokenRepository(db)
	authService := auth.NewAuthService(authUserRepo, tokenRepo, cfg, nil, nil)

	roleHandler := roles.NewRoleHandler(roleService)
	userHandler := users.NewUserHandler(userService)
	authHandler := auth.NewAuthHandler(authService)

	router := chi.NewRouter()
	router.Mount("/api/auth", authHandler.AuthRoutes(cfg))
	router.Mount("/api/roles", roleHandler.Routes(cfg, roleRepo))
	router.Mount("/api/users", userHandler.Routes(cfg, roleRepo))

	adminToken, err := token.GenerateToken(admin.ID, admin.Email.String(), admin.RoleID, cfg.JWTSecret, 1, false)
	require.NoError(t, err)
	userToken, err := token.GenerateToken(common.ID, common.Email.String(), common.RoleID, cfg.JWTSecret, 1, false)
	require.NoError(t, err)

	return &e2eEnv{
		db:          db,
		cfg:         cfg,
		router:      router,
		adminRole:   adminRole,
		userRole:    userRole,
		permissions: permissions,
		admin:       admin,
		common:      common,
		adminToken:  adminToken,
		userToken:   userToken,
	}
}

func (e *e2eEnv) request(t *testing.T, method, path, bearer string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var payload bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&payload).Encode(body))
	}
	req := httptest.NewRequest(method, path, &payload)
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)
	return rec
}
