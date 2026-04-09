// Package superadmin contains HTTP handlers for the superadmin panel.
package superadmin

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository"
)

var validate = validator.New()

// TenantHandler manages tenants from the superadmin panel.
type TenantHandler struct {
	repo repository.TenantRepository
}

// NewTenantHandler creates a new TenantHandler.
func NewTenantHandler(repo repository.TenantRepository) *TenantHandler {
	return &TenantHandler{repo: repo}
}

// ListAll godoc
// @Summary      List all tenants
// @Tags         superadmin/tenants
// @Produce      json
// @Success      200  {array}  map[string]interface{}
// @Security     BearerAuth
// @Router       /api/v1/superadmin/tenants [get]
func (h *TenantHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	tenants, err := h.repo.ListActive(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list tenants")
		return
	}

	out := make([]map[string]any, 0, len(tenants))
	for _, t := range tenants {
		out = append(out, map[string]any{
			"id":        t.ID,
			"slug":      t.Slug,
			"name":      t.Name,
			"is_active": t.IsActive,
		})
	}

	writeJSON(w, http.StatusOK, out)
}

// Get godoc
// @Summary      Get tenant
// @Tags         superadmin/tenants
// @Produce      json
// @Param        id  path  string  true  "Tenant UUID"
// @Success      200  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]string
// @Security     BearerAuth
// @Router       /api/v1/superadmin/tenants/{id} [get]
func (h *TenantHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tenant id")
		return
	}

	t, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, domainErrToStatus(err), err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":        t.ID,
		"slug":      t.Slug,
		"name":      t.Name,
		"is_active": t.IsActive,
		"settings":  t.Settings,
	})
}

// Activate godoc
// @Summary      Activate tenant
// @Tags         superadmin/tenants
// @Param        id  path  string  true  "Tenant UUID"
// @Success      204
// @Security     BearerAuth
// @Router       /api/v1/superadmin/tenants/{id}/activate [patch]
func (h *TenantHandler) Activate(w http.ResponseWriter, r *http.Request) {
	h.setActive(w, r, true)
}

// Deactivate godoc
// @Summary      Deactivate tenant
// @Tags         superadmin/tenants
// @Param        id  path  string  true  "Tenant UUID"
// @Success      204
// @Security     BearerAuth
// @Router       /api/v1/superadmin/tenants/{id}/deactivate [patch]
func (h *TenantHandler) Deactivate(w http.ResponseWriter, r *http.Request) {
	h.setActive(w, r, false)
}

func (h *TenantHandler) setActive(w http.ResponseWriter, r *http.Request, active bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid tenant id")
		return
	}

	t, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, domainErrToStatus(err), err.Error())
		return
	}

	t.IsActive = active
	if err := h.repo.Update(r.Context(), t); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func domainErrToStatus(err error) int {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrAlreadyExists):
		return http.StatusConflict
	case errors.Is(err, domain.ErrUnauthorized):
		return http.StatusUnauthorized
	case errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden
	default:
		return http.StatusInternalServerError
	}
}

func queryInt(r *http.Request, name string, def int) int {
	v := r.URL.Query().Get(name)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return def
	}
	return n
}

var _ = validate  // used in future handlers
var _ = queryInt  // used in future handlers
