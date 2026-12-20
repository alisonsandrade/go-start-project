package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	rolesDomain "github.com/alisonsandrade/go-start-project/internal/roles/domain"
	usersDomain "github.com/alisonsandrade/go-start-project/internal/users/domain"
	"github.com/alisonsandrade/go-start-project/pkg/token"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestRBACSingleTenant(t *testing.T) {
	env := setupE2EEnv(t)

	t.Run("requires authentication and enforces granular permissions", func(t *testing.T) {
		require.Equal(t, http.StatusUnauthorized, env.request(t, http.MethodGet, "/api/users/"+env.common.ID.String(), "", nil).Code)
		require.Equal(t, http.StatusOK, env.request(t, http.MethodGet, "/api/users/me", env.userToken, nil).Code)
		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodGet, "/api/users/"+env.admin.ID.String(), env.userToken, nil).Code)
		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodPost, "/api/roles/", env.userToken, map[string]string{
			"name": "VIEWER",
		}).Code)
	})

	t.Run("completes role CRUD", func(t *testing.T) {
		created := env.request(t, http.MethodPost, "/api/roles/", env.adminToken, map[string]string{
			"name":        "EDITOR",
			"description": "Editors",
		})
		require.Equal(t, http.StatusCreated, created.Code)

		var role rolesDomain.RoleEntity
		require.NoError(t, json.NewDecoder(created.Body).Decode(&role))
		require.NotEqual(t, uuid.Nil, role.ID)
		require.Equal(t, http.StatusOK, env.request(t, http.MethodGet, "/api/roles/"+role.ID.String(), env.adminToken, nil).Code)
		require.Equal(t, http.StatusOK, env.request(t, http.MethodPut, "/api/roles/"+role.ID.String(), env.adminToken, map[string]string{
			"name":        "EDITOR",
			"description": "Updated editors",
		}).Code)
		require.Equal(t, http.StatusOK, env.request(t, http.MethodDelete, "/api/roles/"+role.ID.String(), env.adminToken, nil).Code)
		require.Equal(t, http.StatusNotFound, env.request(t, http.MethodDelete, "/api/roles/"+uuid.NewString(), env.adminToken, nil).Code)
		require.Equal(t, http.StatusConflict, env.request(t, http.MethodDelete, "/api/roles/"+env.adminRole.ID.String(), env.adminToken, nil).Code)
	})

	t.Run("completes user CRUD and global uniqueness checks", func(t *testing.T) {
		created := env.request(t, http.MethodPost, "/api/users/", env.adminToken, map[string]any{
			"name":     "Created User",
			"email":    "created@example.com",
			"password": "StrongPass1",
			"role_id":  env.userRole.ID,
		})
		require.Equal(t, http.StatusCreated, created.Code)

		var createdUser usersDomain.User
		require.NoError(t, json.NewDecoder(created.Body).Decode(&createdUser))
		require.Equal(t, http.StatusOK, env.request(t, http.MethodGet, "/api/users/"+createdUser.ID.String(), env.adminToken, nil).Code)
		require.Equal(t, http.StatusOK, env.request(t, http.MethodPut, "/api/users/"+createdUser.ID.String(), env.adminToken, map[string]any{
			"name":    "Updated Created User",
			"email":   "updated-created@example.com",
			"role_id": env.adminRole.ID,
		}).Code)

		duplicate := env.request(t, http.MethodPost, "/api/users/", env.adminToken, map[string]any{
			"name":     "Duplicate User",
			"email":    env.common.Email.String(),
			"password": "StrongPass1",
			"role_id":  env.userRole.ID,
		})
		require.Equal(t, http.StatusConflict, duplicate.Code)

		require.Equal(t, http.StatusOK, env.request(t, http.MethodDelete, "/api/users/"+createdUser.ID.String(), env.adminToken, nil).Code)
		require.Equal(t, http.StatusNotFound, env.request(t, http.MethodDelete, "/api/users/"+createdUser.ID.String(), env.adminToken, nil).Code)
	})

	t.Run("admin updates user and persists role promotion in DB", func(t *testing.T) {
		created := env.request(t, http.MethodPost, "/api/users/", env.adminToken, map[string]any{
			"name":     "To Promote",
			"email":    "promote@example.com",
			"password": "StrongPass1",
			"role_id":  env.userRole.ID,
		})
		require.Equal(t, http.StatusCreated, created.Code)

		var target usersDomain.User
		require.NoError(t, json.NewDecoder(created.Body).Decode(&target))
		require.Equal(t, env.userRole.ID, target.RoleID)

		updated := env.request(t, http.MethodPut, "/api/users/"+target.ID.String(), env.adminToken, map[string]any{
			"name":    "Now Admin",
			"email":   "promote@example.com",
			"role_id": env.adminRole.ID,
		})
		require.Equal(t, http.StatusOK, updated.Code)

		var reloaded usersDomain.User
		require.NoError(t, env.db.First(&reloaded, "id = ?", target.ID).Error)
		require.Equal(t, env.adminRole.ID, reloaded.RoleID)
		require.Equal(t, "Now Admin", reloaded.Name)
	})

	t.Run("common user cannot edit other users or escalate own role via /me", func(t *testing.T) {
		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodPut, "/api/users/"+env.admin.ID.String(), env.userToken, map[string]any{
			"name": "Hacked Admin",
		}).Code)
		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodDelete, "/api/users/"+env.admin.ID.String(), env.userToken, nil).Code)
		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodGet, "/api/users/", env.userToken, nil).Code)

		selfUpdate := env.request(t, http.MethodPut, "/api/users/me", env.userToken, map[string]any{
			"name":           "Common Updated",
			"role_id":        env.adminRole.ID,
			"is_super_admin": true,
		})
		require.Equal(t, http.StatusOK, selfUpdate.Code)

		var reloaded usersDomain.User
		require.NoError(t, env.db.First(&reloaded, "id = ?", env.common.ID).Error)
		require.Equal(t, env.userRole.ID, reloaded.RoleID)
		require.False(t, reloaded.IsSuperAdmin)
		require.Equal(t, "Common Updated", reloaded.Name)
	})

	t.Run("common user cannot manage roles or assign permissions", func(t *testing.T) {
		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodGet, "/api/roles/", env.userToken, nil).Code)
		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodGet, "/api/roles/"+env.adminRole.ID.String(), env.userToken, nil).Code)
		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodPost, "/api/roles/", env.userToken, map[string]string{
			"name": "VIEWER",
		}).Code)
		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodPut, "/api/roles/"+env.userRole.ID.String(), env.userToken, map[string]string{
			"name":        "USER",
			"description": "Tentativa de edição",
		}).Code)
		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodDelete, "/api/roles/"+env.userRole.ID.String(), env.userToken, nil).Code)
		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodPut, "/api/roles/"+env.userRole.ID.String()+"/permissions", env.userToken, map[string]any{
			"permission_ids": []string{env.permissions[0].ID.String()},
		}).Code)
	})

	t.Run("custom role enforces partial permissions strictly", func(t *testing.T) {
		createdRole := env.request(t, http.MethodPost, "/api/roles/", env.adminToken, map[string]string{
			"name":        "AUDITOR",
			"description": "Somente leitura de usuários",
		})
		require.Equal(t, http.StatusCreated, createdRole.Code)

		var auditorRole rolesDomain.RoleEntity
		require.NoError(t, json.NewDecoder(createdRole.Body).Decode(&auditorRole))

		var readListPerms []rolesDomain.Permission
		require.NoError(t, env.db.Where("code IN ?", []string{
			string(rolesDomain.PermissionListUsers),
			string(rolesDomain.PermissionReadUser),
		}).Find(&readListPerms).Error)
		require.Len(t, readListPerms, 2)

		assignResp := env.request(t, http.MethodPut, "/api/roles/"+auditorRole.ID.String()+"/permissions", env.adminToken, map[string]any{
			"permission_ids": []string{readListPerms[0].ID.String(), readListPerms[1].ID.String()},
		})
		require.Equal(t, http.StatusOK, assignResp.Code)

		auditor, err := usersDomain.NewUser("Auditor User", "auditor@example.com", "StrongPass1", auditorRole.ID)
		require.NoError(t, err)
		require.NoError(t, env.db.Create(auditor).Error)

		auditorToken, err := token.GenerateToken(auditor.ID, auditor.Email.String(), auditor.RoleID, env.cfg.JWTSecret, 1, false)
		require.NoError(t, err)

		require.Equal(t, http.StatusOK, env.request(t, http.MethodGet, "/api/users/", auditorToken, nil).Code)
		require.Equal(t, http.StatusOK, env.request(t, http.MethodGet, "/api/users/"+env.common.ID.String(), auditorToken, nil).Code)
		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodPost, "/api/users/", auditorToken, map[string]any{
			"name":     "Blocked",
			"email":    "blocked@example.com",
			"password": "StrongPass1",
			"role_id":  env.userRole.ID,
		}).Code)
		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodPut, "/api/users/"+env.common.ID.String(), auditorToken, map[string]any{
			"name": "Blocked Update",
		}).Code)
		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodDelete, "/api/users/"+env.common.ID.String(), auditorToken, nil).Code)
		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodGet, "/api/roles/", auditorToken, nil).Code)
		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodPost, "/api/roles/", auditorToken, map[string]string{
			"name": "FORBIDDEN_ROLE",
		}).Code)
	})

	t.Run("demoting ADMIN to USER immediately revokes admin access even with old JWT", func(t *testing.T) {
		tempAdmin, err := usersDomain.NewUser("Temp Admin", "tempadmin@example.com", "StrongPass1", env.adminRole.ID)
		require.NoError(t, err)
		require.NoError(t, env.db.Create(tempAdmin).Error)

		oldAdminToken, err := token.GenerateToken(tempAdmin.ID, tempAdmin.Email.String(), env.adminRole.ID, env.cfg.JWTSecret, 1, false)
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, env.request(t, http.MethodGet, "/api/users/", oldAdminToken, nil).Code)

		demoteResp := env.request(t, http.MethodPut, "/api/users/"+tempAdmin.ID.String(), env.adminToken, map[string]any{
			"name":    "Demoted User",
			"email":   "tempadmin@example.com",
			"role_id": env.userRole.ID,
		})
		require.Equal(t, http.StatusOK, demoteResp.Code)

		var reloaded usersDomain.User
		require.NoError(t, env.db.First(&reloaded, "id = ?", tempAdmin.ID).Error)
		require.Equal(t, env.userRole.ID, reloaded.RoleID)

		require.Equal(t, http.StatusForbidden, env.request(t, http.MethodGet, "/api/users/", oldAdminToken, nil).Code)
	})
}
