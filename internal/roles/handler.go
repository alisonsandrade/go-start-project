// Package roles handler provides orchestration between routes and services.
package roles

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/alisonsandrade/go-start-project/internal/auth"
	"github.com/alisonsandrade/go-start-project/internal/config"
	domainBase "github.com/alisonsandrade/go-start-project/internal/domain"
	"github.com/alisonsandrade/go-start-project/internal/platform"
	"github.com/alisonsandrade/go-start-project/internal/roles/domain"
	"github.com/alisonsandrade/go-start-project/pkg/pagination"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type RoleHandler struct {
	roleService RoleService
	validate    *validator.Validate
}

func NewRoleHandler(roleService RoleService) *RoleHandler {
	return &RoleHandler{
		roleService: roleService,
		validate:    validator.New(),
	}
}

// ListRoles lists all roles.
// @Summary      Listar papéis paginados (RBAC - ADMIN)
// @Description  Retorna lista de perfis do sistema com paginação
// @Tags         Admin
// @Security     BearerAuth
// @Produce      json
// @Param        page  query    int  false  "Número da página (padrão: 1)"
// @Param        limit query    int  false  "Itens por página (padrão: 10, máx: 50)"
// @Success      200   {object} domain.RolePageResponse
// @Failure      401   {object} platform.ErrorResponse
// @Failure      403   {object} platform.ErrorResponse
// @Failure      500   {object} platform.ErrorResponse
// @Router       /api/roles [get]
func (h *RoleHandler) ListRoles(w http.ResponseWriter, r *http.Request) {
	params := pagination.ExtractParams(r, 10, 50)

	roles, err := h.roleService.List(r.Context(), params)
	if err != nil {
		platform.ErrorWithCodeJSON(w, http.StatusInternalServerError, platform.CodeInternalError, "erro ao listar perfis")
		return
	}

	platform.JSON(w, http.StatusOK, roles)
}

// GetRoleByID returns a role by ID.
// @Summary      Get role
// @Description  Returns a role by its UUID
// @Tags         Roles
// @Security     BearerAuth
// @Produce      json
// @Param        id path string true "Role ID"
// @Success      200  {object}  domain.RoleEntity
// @Failure      400  {object}  platform.ErrorResponse
// @Failure      404  {object}  platform.ErrorResponse
// @Failure      500  {object}  platform.ErrorResponse
// @Router       /api/roles/{id} [get]
func (h *RoleHandler) GetRoleByID(w http.ResponseWriter, r *http.Request) {
	roleID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		platform.ErrorWithCodeJSON(w, http.StatusBadRequest, platform.CodeInvalidUUID, "id do perfil inválido")
		return
	}

	role, err := h.roleService.GetByID(r.Context(), roleID)
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			platform.ErrorWithCodeJSON(w, http.StatusNotFound, platform.CodeRoleNotFound, err.Error())
			return
		}

		platform.ErrorWithCodeJSON(w, http.StatusInternalServerError, platform.CodeInternalError, err.Error())
		return
	}

	platform.JSON(w, http.StatusOK, role)
}

// CreateRole creates a new role.
// @Summary      Create role
// @Description  Creates a new role
// @Tags         Roles
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        payload body domain.CreateRoleRequest true "Role payload"
// @Success      201  {object}  domain.RoleEntity
// @Failure      400  {object}  platform.ErrorResponse
// @Failure      409  {object}  platform.ErrorResponse
// @Failure      500  {object}  platform.ErrorResponse
// @Router       /api/roles [post]
func (h *RoleHandler) CreateRole(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateRoleRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		platform.ErrorWithCodeJSON(w, http.StatusBadRequest, platform.CodeInvalidRequestBody, "corpo da requisição inválido")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		platform.ValidationErrorJSON(w, err)
		return
	}

	role := &domain.RoleEntity{
		Name:        req.Name,
		Description: req.Description,
	}

	createdRole, err := h.roleService.Create(r.Context(), role)
	if err != nil {
		if errors.Is(err, ErrRoleAlreadyExists) {
			platform.ErrorWithCodeJSON(w, http.StatusConflict, platform.CodeRoleAlreadyExists, err.Error())
			return
		}

		platform.ErrorWithCodeJSON(w, http.StatusInternalServerError, platform.CodeInternalError, err.Error())
		return
	}

	platform.JSON(w, http.StatusCreated, createdRole)
}

// UpdateRole updates an existing role.
// @Summary      Update role
// @Description  Updates an existing role
// @Tags         Roles
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id path string true "Role ID"
// @Param        payload body domain.UpdateRoleRequest true "Role payload"
// @Success      200  {object}  domain.RoleEntity
// @Failure      400  {object}  platform.ErrorResponse
// @Failure      404  {object}  platform.ErrorResponse
// @Failure      409  {object}  platform.ErrorResponse
// @Failure      500  {object}  platform.ErrorResponse
// @Router       /api/roles/{id} [put]
func (h *RoleHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	roleID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		platform.ErrorWithCodeJSON(w, http.StatusBadRequest, platform.CodeInvalidUUID, "id do perfil inválido")
		return
	}

	var req domain.UpdateRoleRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		platform.ErrorWithCodeJSON(w, http.StatusBadRequest, platform.CodeInvalidRequestBody, "corpo da requisição inválido")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		platform.ValidationErrorJSON(w, err)
		return
	}

	role := &domain.RoleEntity{
		BaseModel: domainBase.BaseModel{
			ID: roleID,
		},
		Name:        req.Name,
		Description: req.Description,
	}

	updatedRole, err := h.roleService.Update(r.Context(), role)
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			platform.ErrorWithCodeJSON(w, http.StatusNotFound, platform.CodeRoleNotFound, err.Error())
			return
		}

		if errors.Is(err, ErrSystemRoleImmutable) {
			platform.ErrorWithCodeJSON(w, http.StatusConflict, platform.CodeSystemRoleImmutable, err.Error())
			return
		}

		platform.ErrorWithCodeJSON(w, http.StatusInternalServerError, platform.CodeInternalError, err.Error())
		return
	}

	platform.JSON(w, http.StatusOK, updatedRole)
}

// DeleteRole deletes a role.
// @Summary      Delete role
// @Description  Deletes a role
// @Tags         Roles
// @Security     BearerAuth
// @Produce      json
// @Param        id path string true "Role ID"
// @Success      200  {object}  platform.MessageResponse
// @Failure      400  {object}  platform.ErrorResponse
// @Failure      404  {object}  platform.ErrorResponse
// @Failure      409  {object}  platform.ErrorResponse
// @Failure      500  {object}  platform.ErrorResponse
// @Router       /api/roles/{id} [delete]
func (h *RoleHandler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	roleID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		platform.ErrorWithCodeJSON(w, http.StatusBadRequest, platform.CodeInvalidUUID, "id do perfil inválido")
		return
	}

	err = h.roleService.Delete(r.Context(), roleID)
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			platform.ErrorWithCodeJSON(w, http.StatusNotFound, platform.CodeRoleNotFound, err.Error())
			return
		}

		if errors.Is(err, ErrSystemRoleImmutable) {
			platform.ErrorWithCodeJSON(w, http.StatusConflict, platform.CodeSystemRoleImmutable, err.Error())
			return
		}

		platform.ErrorWithCodeJSON(w, http.StatusInternalServerError, platform.CodeInternalError, err.Error())
		return
	}

	platform.JSON(w, http.StatusOK, platform.MessageResponse{
		Message: "Perfil removido com sucesso",
	})
}

// ReplacePermissions replaces all permissions assigned to a role.
// @Summary      Replace role permissions
// @Description  Replaces all permissions assigned to a role
// @Tags         Roles
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id path string true "Role ID"
// @Param        payload body domain.ReplacePermissionsRequest true "Permission IDs"
// @Success      200  {object}  platform.MessageResponse
// @Failure      400  {object}  platform.ErrorResponse
// @Failure      404  {object}  platform.ErrorResponse
// @Failure      409  {object}  platform.ErrorResponse
// @Failure      500  {object}  platform.ErrorResponse
// @Router       /api/roles/{id}/permissions [put]
func (h *RoleHandler) ReplacePermissions(w http.ResponseWriter, r *http.Request) {
	roleID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		platform.ErrorWithCodeJSON(w, http.StatusBadRequest, platform.CodeInvalidUUID, "id do perfil inválido")
		return
	}

	var req domain.ReplacePermissionsRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		platform.ErrorWithCodeJSON(w, http.StatusBadRequest, platform.CodeInvalidRequestBody, "corpo da requisição inválido")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		platform.ValidationErrorJSON(w, err)
		return
	}

	err = h.roleService.ReplacePermissions(
		r.Context(),
		roleID,
		req.PermissionIDs,
	)
	if err != nil {
		if errors.Is(err, ErrRoleNotFound) {
			platform.ErrorWithCodeJSON(w, http.StatusNotFound, platform.CodeRoleNotFound, err.Error())
			return
		}

		if errors.Is(err, ErrInvalidPermissions) {
			platform.ErrorWithCodeJSON(w, http.StatusBadRequest, platform.CodeInvalidPermissions, err.Error())
			return
		}

		if errors.Is(err, ErrSystemRoleImmutable) {
			platform.ErrorWithCodeJSON(w, http.StatusConflict, platform.CodeSystemRoleImmutable, err.Error())
			return
		}

		platform.ErrorWithCodeJSON(w, http.StatusInternalServerError, platform.CodeInternalError, err.Error())
		return
	}

	platform.JSON(w, http.StatusOK, platform.MessageResponse{
		Message: "Permissões do perfil atualizadas com sucesso",
	})
}

// Routes registers role routes with granular RBAC permissions.
func (h *RoleHandler) Routes(cfg *config.Config, roleRepo RoleRepository) chi.Router {
	r := chi.NewRouter()

	r.Use(auth.AuthMiddleware(cfg))

	r.With(RequirePermission(roleRepo, domain.PermissionReadRole)).Get("/", h.ListRoles)
	r.With(RequirePermission(roleRepo, domain.PermissionReadRole)).Get("/{id}", h.GetRoleByID)
	r.With(RequirePermission(roleRepo, domain.PermissionCreateRole)).Post("/", h.CreateRole)
	r.With(RequirePermission(roleRepo, domain.PermissionUpdateRole)).Put("/{id}", h.UpdateRole)
	r.With(RequirePermission(roleRepo, domain.PermissionDeleteRole)).Delete("/{id}", h.DeleteRole)
	r.With(RequirePermission(roleRepo, domain.PermissionAssignRolePermissions)).Put("/{id}/permissions", h.ReplacePermissions)

	return r
}
