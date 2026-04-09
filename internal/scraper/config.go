// Package scraper provides a universal CSS-selector-based web scraper for product catalogs.
package scraper

// Config holds per-tenant scraper configuration (stored in tenants.settings JSONB).
type Config struct {
	URL             string          `json:"url"`              // entry-point URL
	Pagination      PaginationConfig `json:"pagination"`
	ProductSelector string          `json:"product_selector"` // CSS selector for each product card
	Fields          map[string]FieldMapping `json:"fields"`
}

// PaginationConfig describes how to move through paginated catalogs.
type PaginationConfig struct {
	Type     string `json:"type"`     // "next_button", "offset_param", "none"
	Selector string `json:"selector"` // CSS selector for "next page" link (for next_button)
	Param    string `json:"param"`    // URL query param name (for offset_param)
	Step     int    `json:"step"`     // increment per page (for offset_param)
	MaxPages int    `json:"max_pages"` // safety limit; 0 = unlimited
}

// FieldMapping describes how to extract one field from a product card.
type FieldMapping struct {
	Selector  string `json:"selector"`   // CSS selector (relative to product card)
	Attr      string `json:"attr"`       // "text", or an HTML attribute like "src", "href", "data-id"
	Transform string `json:"transform"`  // optional: "price" (strip non-numeric, parse decimal)
}
