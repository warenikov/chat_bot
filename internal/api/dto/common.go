// Package dto contains request and response data transfer objects for the REST API.
package dto

// ErrorResponse is returned for all error responses.
type ErrorResponse struct {
	Error string `json:"error"`
}

// PaginatedResponse wraps a list of items with total count.
type PaginatedResponse[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
}

// UserListResponse is a paginated list of users (used in Swagger docs).
type UserListResponse struct {
	Items []UserResponse `json:"items"`
	Total int            `json:"total"`
}

// OrderListResponse is a paginated list of orders (used in Swagger docs).
type OrderListResponse struct {
	Items []OrderResponse `json:"items"`
	Total int             `json:"total"`
}
