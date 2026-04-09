package admin

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/warenikov/chat_bot/internal/api/dto"
	apimw "github.com/warenikov/chat_bot/internal/api/middleware"
	"github.com/warenikov/chat_bot/internal/service"
)

// UserHandler handles buyer (end-user) read endpoints for admins.
type UserHandler struct {
	svc service.UserService
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// List godoc
// @Summary      List users
// @Tags         admin/users
// @Produce      json
// @Param        limit   query  int  false  "Page size"
// @Param        offset  query  int  false  "Page offset"
// @Success      200  {object}  dto.PaginatedResponse[dto.UserResponse]
// @Security     BearerAuth
// @Router       /api/v1/admin/users [get]
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	claims := apimw.ClaimsFromContext(r.Context())
	limit := queryInt(r, "limit", 20)
	offset := queryInt(r, "offset", 0)

	users, total, err := h.svc.List(r.Context(), claims.TenantID, limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list users")
		return
	}

	items := make([]dto.UserResponse, 0, len(users))
	for _, u := range users {
		items = append(items, dto.UserResponse{
			ID:               u.ID.String(),
			TelegramID:       u.TelegramID,
			Username:         u.Username,
			FirstName:        u.FirstName,
			LastName:         u.LastName,
			TasteProfile:     u.TasteProfile,
			InteractionCount: u.InteractionCount,
			LastFeedbackAt:   u.LastFeedbackAt,
			CreatedAt:        u.CreatedAt,
		})
	}

	writeJSON(w, http.StatusOK, dto.PaginatedResponse[dto.UserResponse]{Items: items, Total: total})
}

// DeleteTasteProfile godoc
// @Summary      Delete user taste profile
// @Description  Clears the AI-generated taste profile for a user (owner only)
// @Tags         admin/users
// @Param        id  path  string  true  "User UUID"
// @Success      204
// @Failure      404  {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/admin/users/{id}/taste-profile [delete]
func (h *UserHandler) DeleteTasteProfile(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	if err := h.svc.UpdateTasteProfile(r.Context(), id, ""); err != nil {
		writeError(w, domainErrToStatus(err), err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
