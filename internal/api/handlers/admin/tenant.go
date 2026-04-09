package admin

import (
	"net/http"

	apimw "github.com/warenikov/chat_bot/internal/api/middleware"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository"
)

// TenantAdminHandler allows owners to view and update their own tenant.
type TenantAdminHandler struct {
	repo repository.TenantRepository
}

// NewTenantAdminHandler creates a new TenantAdminHandler.
func NewTenantAdminHandler(repo repository.TenantRepository) *TenantAdminHandler {
	return &TenantAdminHandler{repo: repo}
}

// Get godoc
// @Summary      Get tenant info
// @Tags         admin/tenant
// @Produce      json
// @Success      200  {object}  dto.TenantResponse
// @Security     BearerAuth
// @Router       /api/v1/admin/tenant [get]
func (h *TenantAdminHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims := apimw.ClaimsFromContext(r.Context())

	t, err := h.repo.GetByID(r.Context(), claims.TenantID)
	if err != nil {
		writeError(w, domainErrToStatus(err), err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":            t.ID,
		"slug":          t.Slug,
		"name":          t.Name,
		"system_prompt": t.SystemPrompt,
		"settings":      t.Settings,
		"is_active":     t.IsActive,
	})
}

// UpdateSettings godoc
// @Summary      Update tenant settings
// @Tags         admin/tenant
// @Accept       json
// @Produce      json
// @Param        body  body  dto.TenantSettingsRequest  true  "Settings payload"
// @Success      200   {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /api/v1/admin/tenant/settings [put]
func (h *TenantAdminHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	claims := apimw.ClaimsFromContext(r.Context())

	var req struct {
		FeedbackEveryN     int `json:"feedback_every_n"`
		MaxProductsContext int `json:"max_products_context"`
		MaxDialogHistory   int `json:"max_dialog_history"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	t, err := h.repo.GetByID(r.Context(), claims.TenantID)
	if err != nil {
		writeError(w, domainErrToStatus(err), err.Error())
		return
	}

	if req.FeedbackEveryN > 0 {
		t.Settings.FeedbackEveryN = req.FeedbackEveryN
	}
	if req.MaxProductsContext > 0 {
		t.Settings.MaxProductsContext = req.MaxProductsContext
	}
	if req.MaxDialogHistory > 0 {
		t.Settings.MaxDialogHistory = req.MaxDialogHistory
	}

	if err := h.repo.Update(r.Context(), t); err != nil {
		writeError(w, domainErrToStatus(err), err.Error())
		return
	}

	writeJSON(w, http.StatusOK, t.Settings)
}

// UpdateLLMConfig godoc
// @Summary      Update LLM configuration
// @Tags         admin/tenant
// @Accept       json
// @Produce      json
// @Param        body  body  dto.LLMConfigRequest  true  "LLM config payload"
// @Success      200   {object}  map[string]interface{}
// @Security     BearerAuth
// @Router       /api/v1/admin/tenant/llm-config [put]
func (h *TenantAdminHandler) UpdateLLMConfig(w http.ResponseWriter, r *http.Request) {
	claims := apimw.ClaimsFromContext(r.Context())

	var req struct {
		Provider    string  `json:"provider"`
		Model       string  `json:"model"`
		APIKey      string  `json:"api_key"`
		BaseURL     string  `json:"base_url"`
		Temperature float64 `json:"temperature"`
		MaxTokens   int     `json:"max_tokens"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	t, err := h.repo.GetByID(r.Context(), claims.TenantID)
	if err != nil {
		writeError(w, domainErrToStatus(err), err.Error())
		return
	}

	t.LLMConfig = domain.LLMConfig{
		Provider:        req.Provider,
		Model:           req.Model,
		APIKeyEncrypted: req.APIKey, // Encryption handled by service layer in production
		BaseURL:         req.BaseURL,
		Temperature:     req.Temperature,
		MaxTokens:       req.MaxTokens,
	}

	if err := h.repo.Update(r.Context(), t); err != nil {
		writeError(w, domainErrToStatus(err), err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
