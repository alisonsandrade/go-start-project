package e2e

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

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

func TestRBACSingleTenant(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:rbac_e2e?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&rolesDomain.Permission{},
		&rolesDomain.RoleEntity{},
		&usersDomain.User{},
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

	cfg := &config.Config{JWTSecret: "single-tenant-rbac-test-secret"}
	roleRepo := roles.NewRoleRepository(db)
	roleService := roles.NewRoleService(roleRepo)
	userRepo := users.NewUserRepository(db)
	userService := users.NewUserService(userRepo, roleRepo, nil)
	roleHandler := roles.NewRoleHandler(roleService)
	userHandler := users.NewUserHandler(userService)

	router := chi.NewRouter()
	router.Mount("/api/roles", roleHandler.Routes(cfg, roleRepo))
	router.Mount("/api/users", userHandler.Routes(cfg, roleRepo))

	adminToken, err := token.GenerateToken(admin.ID, admin.Email.String(), admin.RoleID, cfg.JWTSecret, 1, false)
	require.NoError(t, err)
	userToken, err := token.GenerateToken(common.ID, common.Email.String(), common.RoleID, cfg.JWTSecret, 1, false)
	require.NoError(t, err)

	request := func(method, path, bearer string, body any) *httptest.ResponseRecorder {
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
		router.ServeHTTP(rec, req)
		return rec
	}

	t.Run("requires authentication and enforces granular permissions", func(t *testing.T) {
		require.Equal(t, http.StatusUnauthorized, request(http.MethodGet, "/api/users/"+common.ID.String(), "", nil).Code)
		require.Equal(t, http.StatusOK, request(http.MethodGet, "/api/users/me", userToken, nil).Code)
		require.Equal(t, http.StatusForbidden, request(http.MethodGet, "/api/users/"+admin.ID.String(), userToken, nil).Code)
		require.Equal(t, http.StatusForbidden, request(http.MethodPost, "/api/roles/", userToken, map[string]string{
			"name": "VIEWER",
		}).Code)
	})

	t.Run("completes role CRUD", func(t *testing.T) {
		created := request(http.MethodPost, "/api/roles/", adminToken, map[string]string{
			"name":        "EDITOR",
			"description": "Editors",
		})
		require.Equal(t, http.StatusCreated, created.Code)

		var role rolesDomain.RoleEntity
		require.NoError(t, json.NewDecoder(created.Body).Decode(&role))
		require.NotEqual(t, uuid.Nil, role.ID)
		require.Equal(t, http.StatusOK, request(http.MethodGet, "/api/roles/"+role.ID.String(), adminToken, nil).Code)
		require.Equal(t, http.StatusOK, request(http.MethodPut, "/api/roles/"+role.ID.String(), adminToken, map[string]string{
			"name":        "EDITOR",
			"description": "Updated editors",
		}).Code)
		require.Equal(t, http.StatusOK, request(http.MethodDelete, "/api/roles/"+role.ID.String(), adminToken, nil).Code)
		require.Equal(t, http.StatusNotFound, request(http.MethodDelete, "/api/roles/"+uuid.NewString(), adminToken, nil).Code)
		require.Equal(t, http.StatusConflict, request(http.MethodDelete, "/api/roles/"+adminRole.ID.String(), adminToken, nil).Code)
	})

	t.Run("completes user CRUD and global uniqueness checks", func(t *testing.T) {
		created := request(http.MethodPost, "/api/users/", adminToken, map[string]any{
			"name":     "Created User",
			"email":    "created@example.com",
			"password": "StrongPass1",
			"role_id":  userRole.ID,
		})
		require.Equal(t, http.StatusCreated, created.Code)

		var createdUser usersDomain.User
		require.NoError(t, json.NewDecoder(created.Body).Decode(&createdUser))
		require.Equal(t, http.StatusOK, request(http.MethodGet, "/api/users/"+createdUser.ID.String(), adminToken, nil).Code)
		require.Equal(t, http.StatusOK, request(http.MethodPut, "/api/users/"+createdUser.ID.String(), adminToken, map[string]any{
			"name":    "Updated Created User",
			"email":   "updated-created@example.com",
			"role_id": adminRole.ID,
		}).Code)

		duplicate := request(http.MethodPost, "/api/users/", adminToken, map[string]any{
			"name":     "Duplicate User",
			"email":    common.Email.String(),
			"password": "StrongPass1",
			"role_id":  userRole.ID,
		})
		require.Equal(t, http.StatusConflict, duplicate.Code)

		require.Equal(t, http.StatusOK, request(http.MethodDelete, "/api/users/"+createdUser.ID.String(), adminToken, nil).Code)
		require.Equal(t, http.StatusNotFound, request(http.MethodDelete, "/api/users/"+createdUser.ID.String(), adminToken, nil).Code)
	})
}
