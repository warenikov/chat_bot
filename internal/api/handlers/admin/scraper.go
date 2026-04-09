package admin

import (
	"encoding/json"
	"net/http"

	apimw "github.com/warenikov/chat_bot/internal/api/middleware"
	"github.com/warenikov/chat_bot/internal/scraper"
)

// ScraperHandler triggers on-demand catalog scraping.
type ScraperHandler struct {
	importer *scraper.Importer
}

// NewScraperHandler creates a new ScraperHandler.
func NewScraperHandler(importer *scraper.Importer) *ScraperHandler {
	return &ScraperHandler{importer: importer}
}

// Run godoc
// @Summary      Run scraper
// @Description  Trigger a one-off product catalog scrape for the authenticated tenant
// @Tags         admin/scraper
// @Accept       json
// @Produce      json
// @Param        body  body  scraper.Config  true  "Scraper configuration"
// @Success      200   {object}  scraper.ImportResult
// @Failure      400   {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/admin/scraper/run [post]
func (h *ScraperHandler) Run(w http.ResponseWriter, r *http.Request) {
	claims := apimw.ClaimsFromContext(r.Context())

	var cfg scraper.Config
	if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
		writeError(w, http.StatusBadRequest, "invalid scraper config: "+err.Error())
		return
	}

	if cfg.URL == "" {
		writeError(w, http.StatusBadRequest, "url is required")
		return
	}
	if cfg.ProductSelector == "" {
		writeError(w, http.StatusBadRequest, "product_selector is required")
		return
	}

	result, err := h.importer.Run(r.Context(), claims.TenantID, cfg)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, result)
}
