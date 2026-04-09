package admin

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/warenikov/chat_bot/internal/api/dto"
	apimw "github.com/warenikov/chat_bot/internal/api/middleware"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository"
)

// OrderHandler handles order endpoints for admins.
type OrderHandler struct {
	repo repository.OrderRepository
}

// NewOrderHandler creates a new OrderHandler.
func NewOrderHandler(repo repository.OrderRepository) *OrderHandler {
	return &OrderHandler{repo: repo}
}

// List godoc
// @Summary      List orders
// @Tags         admin/orders
// @Produce      json
// @Param        status  query  string  false  "Filter by status"
// @Param        limit   query  int     false  "Page size"
// @Param        offset  query  int     false  "Page offset"
// @Success      200  {object}  dto.PaginatedResponse[dto.OrderResponse]
// @Security     BearerAuth
// @Router       /api/v1/admin/orders [get]
func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	claims := apimw.ClaimsFromContext(r.Context())
	status := domain.OrderStatus(r.URL.Query().Get("status"))
	limit := queryInt(r, "limit", 20)
	offset := queryInt(r, "offset", 0)

	orders, total, err := h.repo.List(r.Context(), claims.TenantID, status, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list orders")
		return
	}

	items := make([]dto.OrderResponse, 0, len(orders))
	for _, o := range orders {
		items = append(items, toOrderResponse(o))
	}

	writeJSON(w, http.StatusOK, dto.PaginatedResponse[dto.OrderResponse]{Items: items, Total: total})
}

// Get godoc
// @Summary      Get order
// @Tags         admin/orders
// @Produce      json
// @Param        id  path  string  true  "Order UUID"
// @Success      200  {object}  dto.OrderResponse
// @Failure      404  {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/admin/orders/{id} [get]
func (h *OrderHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims := apimw.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid order id")
		return
	}

	o, err := h.repo.GetByID(r.Context(), claims.TenantID, id)
	if err != nil {
		writeError(w, domainErrToStatus(err), err.Error())
		return
	}

	writeJSON(w, http.StatusOK, toOrderResponse(*o))
}

// UpdateStatus godoc
// @Summary      Update order status
// @Tags         admin/orders
// @Accept       json
// @Produce      json
// @Param        id    path  string                       true  "Order UUID"
// @Param        body  body  dto.UpdateOrderStatusRequest true  "New status"
// @Success      200   {object}  dto.OrderResponse
// @Failure      400   {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/admin/orders/{id}/status [patch]
func (h *OrderHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	claims := apimw.ClaimsFromContext(r.Context())
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid order id")
		return
	}

	var req dto.UpdateOrderStatusRequest
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.repo.UpdateStatus(r.Context(), id, domain.OrderStatus(req.Status)); err != nil {
		writeError(w, domainErrToStatus(err), err.Error())
		return
	}

	o, err := h.repo.GetByID(r.Context(), claims.TenantID, id)
	if err != nil {
		writeError(w, domainErrToStatus(err), err.Error())
		return
	}

	writeJSON(w, http.StatusOK, toOrderResponse(*o))
}

func toOrderResponse(o domain.Order) dto.OrderResponse {
	items := make([]dto.OrderItemResponse, 0, len(o.Items))
	for _, i := range o.Items {
		items = append(items, dto.OrderItemResponse{
			ID:        i.ID.String(),
			ProductID: i.ProductID.String(),
			Quantity:  i.Quantity,
			Price:     i.Price,
		})
	}
	return dto.OrderResponse{
		ID:          o.ID.String(),
		UserID:      o.UserID.String(),
		Status:      string(o.Status),
		TotalAmount: o.TotalAmount,
		Currency:    o.Currency,
		Items:       items,
		CreatedAt:   o.CreatedAt,
	}
}
