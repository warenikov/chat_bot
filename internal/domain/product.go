package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Product represents a single item in a tenant's catalog.
type Product struct {
	ID          uuid.UUID
	TenantID    uuid.UUID
	ExternalID  string
	Name        string
	Description string
	Composition string
	ImageURL    string
	Price       decimal.Decimal
	Currency    string
	IsAvailable bool
	Attributes  map[string]any
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// ProductFilter is used to query/list products.
type ProductFilter struct {
	Query       string
	MinPrice    *decimal.Decimal
	MaxPrice    *decimal.Decimal
	Attributes  map[string]any
	IsAvailable *bool
	Limit       int
	Offset      int
}

// SearchResult is returned by product search operations.
type SearchResult struct {
	Products  []Product
	Total     int
	QueryUsed string
}
