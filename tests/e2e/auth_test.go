package e2e

import (
	"encoding/json"
	"net/http"
	"testing"

	usersDomain "github.com/alisonsandrade/go-start-project/internal/users/domain"
	"github.com/stretchr/testify/require"
)

func TestAuthLifecycle(t *testing.T) {
	env := setupE2EEnv(t)

	t.Run("deactivated user cannot login", func(t *testing.T) {
		activeUser, err := usersDomain.NewUser("Active User", "active@example.com", "StrongPass1", env.userRole.ID)
		require.NoError(t, err)
		require.NoError(t, env.db.Create(activeUser).Error)

		loginOK := env.request(t, http.MethodPost, "/api/auth/login", "", map[string]string{
			"email":    "active@example.com",
			"password": "StrongPass1",
		})
		require.Equal(t, http.StatusOK, loginOK.Code)

		isActive := false
		deactivateResp := env.request(t, http.MethodPut, "/api/users/"+activeUser.ID.String(), env.adminToken, map[string]any{
			"name":      "Active User",
			"email":     "active@example.com",
			"role_id":   env.userRole.ID,
			"is_active": isActive,
		})
		require.Equal(t, http.StatusOK, deactivateResp.Code)

		var reloaded usersDomain.User
		require.NoError(t, env.db.First(&reloaded, "id = ?", activeUser.ID).Error)
		require.False(t, reloaded.IsActive)

		loginBlocked := env.request(t, http.MethodPost, "/api/auth/login", "", map[string]string{
			"email":    "active@example.com",
			"password": "StrongPass1",
		})
		require.Contains(t, []int{http.StatusUnauthorized, http.StatusForbidden}, loginBlocked.Code)
	})

	t.Run("public register assigns USER role and rejects duplicate email", func(t *testing.T) {
		resp := env.request(t, http.MethodPost, "/api/auth/register", "", map[string]any{
			"name":           "New Registered User",
			"email":          "registered@example.com",
			"password":       "StrongPass1",
			"role_id":        env.adminRole.ID, // deve ser ignorado
			"is_super_admin": true,             // deve ser ignorado
		})
		require.Equal(t, http.StatusCreated, resp.Code)

		var created usersDomain.User
		require.NoError(t, env.db.First(&created, "email = ?", "registered@example.com").Error)
		require.Equal(t, env.userRole.ID, created.RoleID)
		require.False(t, created.IsSuperAdmin)

		dup := env.request(t, http.MethodPost, "/api/auth/register", "", map[string]any{
			"name":     "Duplicate Registered",
			"email":    "registered@example.com",
			"password": "StrongPass1",
		})
		require.Equal(t, http.StatusConflict, dup.Code)
	})

	t.Run("refresh token rotates and logout revokes session", func(t *testing.T) {
		loginResp := env.request(t, http.MethodPost, "/api/auth/login", "", map[string]string{
			"email":    env.common.Email.String(),
			"password": "StrongPass1",
		})
		require.Equal(t, http.StatusOK, loginResp.Code)

		var loginData struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		}
		require.NoError(t, json.NewDecoder(loginResp.Body).Decode(&loginData))
		require.NotEmpty(t, loginData.RefreshToken)

		// Usa o refresh token para obter um novo par
		refreshResp := env.request(t, http.MethodPost, "/api/auth/refresh", "", map[string]string{
			"refresh_token": loginData.RefreshToken,
		})
		require.Equal(t, http.StatusOK, refreshResp.Code)

		var refreshedData struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
		}
		require.NoError(t, json.NewDecoder(refreshResp.Body).Decode(&refreshedData))
		require.NotEmpty(t, refreshedData.RefreshToken)

		// Refresh token antigo não pode ser reutilizado
		reuseResp := env.request(t, http.MethodPost, "/api/auth/refresh", "", map[string]string{
			"refresh_token": loginData.RefreshToken,
		})
		require.Equal(t, http.StatusUnauthorized, reuseResp.Code)

		// Logout revoga o refresh token atual
		logoutResp := env.request(t, http.MethodPost, "/api/auth/logout", refreshedData.AccessToken, map[string]string{
			"refresh_token": refreshedData.RefreshToken,
		})
		require.Contains(t, []int{http.StatusOK, http.StatusNoContent}, logoutResp.Code)

		afterLogout := env.request(t, http.MethodPost, "/api/auth/refresh", "", map[string]string{
			"refresh_token": refreshedData.RefreshToken,
		})
		require.Equal(t, http.StatusUnauthorized, afterLogout.Code)
	})
}
