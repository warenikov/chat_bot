package dto

import "github.com/shopspring/decimal"

// ProductResponse is the API representation of a product.
type ProductResponse struct {
	ID          string          `json:"id"`
	ExternalID  string          `json:"external_id,omitempty"`
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Composition string          `json:"composition,omitempty"`
	ImageURL    string          `json:"image_url,omitempty"`
	Price       decimal.Decimal `json:"price"`
	Currency    string          `json:"currency"`
	IsAvailable bool            `json:"is_available"`
	Attributes  map[string]any  `json:"attributes,omitempty"`
}

// CreateProductRequest is the payload for creating a product.
type CreateProductRequest struct {
	ExternalID  string          `json:"external_id"`
	Name        string          `json:"name"        validate:"required,min=1"`
	Description string          `json:"description"`
	Composition string          `json:"composition"`
	ImageURL    string          `json:"image_url"`
	Price       decimal.Decimal `json:"price"`
	Currency    string          `json:"currency"    validate:"required"`
	IsAvailable bool            `json:"is_available"`
	Attributes  map[string]any  `json:"attributes"`
}

// UpdateProductRequest is the payload for updating a product.
type UpdateProductRequest struct {
	Name        string          `json:"name"         validate:"required,min=1"`
	Description string          `json:"description"`
	Composition string          `json:"composition"`
	ImageURL    string          `json:"image_url"`
	Price       decimal.Decimal `json:"price"`
	Currency    string          `json:"currency"     validate:"required"`
	IsAvailable bool            `json:"is_available"`
	Attributes  map[string]any  `json:"attributes"`
}

// ProductListResponse wraps paginated product results.
type ProductListResponse struct {
	Products []ProductResponse `json:"products"`
	Total    int               `json:"total"`
}
