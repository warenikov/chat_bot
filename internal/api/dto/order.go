package dto

import (
	"time"

	"github.com/shopspring/decimal"
)

// OrderResponse is the API representation of an order.
type OrderResponse struct {
	ID          string             `json:"id"`
	UserID      string             `json:"user_id"`
	Status      string             `json:"status"`
	TotalAmount decimal.Decimal    `json:"total_amount"`
	Currency    string             `json:"currency"`
	Items       []OrderItemResponse `json:"items,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
}

// OrderItemResponse is the API representation of an order item.
type OrderItemResponse struct {
	ID        string          `json:"id"`
	ProductID string          `json:"product_id"`
	Quantity  int             `json:"quantity"`
	Price     decimal.Decimal `json:"price"`
}

// UpdateOrderStatusRequest is the payload for changing order status.
type UpdateOrderStatusRequest struct {
	Status string `json:"status" validate:"required"`
}
