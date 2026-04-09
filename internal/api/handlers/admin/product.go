// Package admin contains HTTP handlers for the admin panel (owner + manager).
package admin

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/warenikov/chat_bot/internal/api/dto"
	apimw "github.com/warenikov/chat_bot/internal/api/middleware"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/service"
)

// ProductHandler handles product CRUD endpoints.
type ProductHandler struct {
	svc service.ProductService
}

// NewProductHandler creates a new ProductHandler.
func NewProductHandler(svc service.ProductService) *ProductHandler {
	return &ProductHandler{svc: svc}
}

// List godoc
// @Summary      List products
// @Tags         admin/products
// @Produce      json
// @Param        limit   query  int  false  "Page size (default 20)"
// @Param        offset  query  int  false  "Page offset"
// @Success      200  {object}  dto.ProductListResponse
// @Security     BearerAuth
// @Router       /api/v1/admin/products [get]
func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	claims := apimw.ClaimsFromContext(r.Context())
	limit := queryInt(r, "limit", 20)
	offset := queryInt(r, "offset", 0)

	result, err := h.svc.List(r.Context(), claims.TenantID, domain.ProductFilter{Limit: limit, Offset: offset})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list products")
		return
	}

	resp := dto.ProductListResponse{Total: result.Total}
	for _, p := range result.Products {
		resp.Products = append(resp.Products, toProductResponse(p))
	}
	writeJSON(w, http.StatusOK, resp)
}

// Create godoc
// @Summary      Create product
// @Tags         admin/products
// @Accept       json
// @Produce      json
// @Param        body  body      dto.CreateProductRequest  true  "Product payload"
// @Success      201   {object}  dto.ProductResponse
// @Failure      400   {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/admin/products [post]
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims := apimw.ClaimsFromContext(r.Context())

	var req dto.CreateProductRequest
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	p := &domain.Product{
		TenantID:    claims.TenantID,
		ExternalID:  req.ExternalID,
		Name:        req.Name,
		Description: req.Description,
		Composition: req.Composition,
		ImageURL:    req.ImageURL,
		Price:       req.Price,
		Currency:    req.Currency,
		IsAvailable: req.IsAvailable,
		Attributes:  req.Attributes,
	}

	if err := h.svc.Create(r.Context(), claims.TenantID, p); err != nil {
		writeError(w, domainErrToStatus(err), err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, toProductResponse(*p))
}

// Get godoc
// @Summary      Get product
// @Tags         admin/products
// @Produce      json
// @Param        id  path  string  true  "Product UUID"
// @Success      200  {object}  dto.ProductResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/admin/products/{id} [get]
func (h *ProductHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims := apimw.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid product id")
		return
	}

	p, err := h.svc.Get(r.Context(), claims.TenantID, id)
	if err != nil {
		writeError(w, domainErrToStatus(err), err.Error())
		return
	}

	writeJSON(w, http.StatusOK, toProductResponse(*p))
}

// Update godoc
// @Summary      Update product
// @Tags         admin/products
// @Accept       json
// @Produce      json
// @Param        id    path  string                    true  "Product UUID"
// @Param        body  body  dto.UpdateProductRequest  true  "Update payload"
// @Success      200   {object}  dto.ProductResponse
// @Failure      400   {object}  dto.ErrorResponse
// @Failure      404   {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/admin/products/{id} [put]
func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims := apimw.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid product id")
		return
	}

	var req dto.UpdateProductRequest
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	p := &domain.Product{
		ID:          id,
		TenantID:    claims.TenantID,
		Name:        req.Name,
		Description: req.Description,
		Composition: req.Composition,
		ImageURL:    req.ImageURL,
		Price:       req.Price,
		Currency:    req.Currency,
		IsAvailable: req.IsAvailable,
		Attributes:  req.Attributes,
	}

	if err := h.svc.Update(r.Context(), claims.TenantID, p); err != nil {
		writeError(w, domainErrToStatus(err), err.Error())
		return
	}

	writeJSON(w, http.StatusOK, toProductResponse(*p))
}

// Delete godoc
// @Summary      Delete product
// @Tags         admin/products
// @Param        id  path  string  true  "Product UUID"
// @Success      204
// @Failure      404  {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/admin/products/{id} [delete]
func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims := apimw.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid product id")
		return
	}

	if err := h.svc.Delete(r.Context(), claims.TenantID, id); err != nil {
		writeError(w, domainErrToStatus(err), err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func toProductResponse(p domain.Product) dto.ProductResponse {
	return dto.ProductResponse{
		ID:          p.ID.String(),
		ExternalID:  p.ExternalID,
		Name:        p.Name,
		Description: p.Description,
		Composition: p.Composition,
		ImageURL:    p.ImageURL,
		Price:       p.Price,
		Currency:    p.Currency,
		IsAvailable: p.IsAvailable,
		Attributes:  p.Attributes,
	}
}
