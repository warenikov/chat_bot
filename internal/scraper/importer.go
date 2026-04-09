package scraper

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/service"
)

// ImportResult summarises a scrape-and-import run.
type ImportResult struct {
	Imported int
	Updated  int
	Errors   []string
}

// Importer scrapes a tenant's catalog and upserts the results via ProductService.
type Importer struct {
	productSvc service.ProductService
}

// NewImporter creates a new Importer.
func NewImporter(productSvc service.ProductService) *Importer {
	return &Importer{productSvc: productSvc}
}

// Run performs a full scrape-and-import cycle for the given tenant.
func (im *Importer) Run(ctx context.Context, tenantID uuid.UUID, cfg Config) (ImportResult, error) {
	s := New(cfg)
	scraped := s.Run(ctx)

	result := ImportResult{Errors: scraped.Errors}

	products := make([]domain.Product, 0, len(scraped.Products))
	for _, raw := range scraped.Products {
		p, err := rawToProduct(tenantID, raw)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("convert product: %v", err))
			continue
		}
		products = append(products, p)
	}

	if len(products) == 0 {
		slog.Info("scraper: no products to import", "tenant_id", tenantID)
		return result, nil
	}

	if err := im.productSvc.BulkImport(ctx, tenantID, products); err != nil {
		return result, fmt.Errorf("bulk import: %w", err)
	}

	result.Imported = len(products)
	slog.Info("scraper: import done", "tenant_id", tenantID, "count", result.Imported)
	return result, nil
}

// rawToProduct converts a RawProduct map to a domain.Product.
func rawToProduct(tenantID uuid.UUID, raw RawProduct) (domain.Product, error) {
	p := domain.Product{
		ID:          uuid.New(),
		TenantID:    tenantID,
		IsAvailable: true,
		Currency:    "RUB",
	}

	if v := raw["external_id"]; v != "" {
		p.ExternalID = v
	}
	if v := raw["name"]; v != "" {
		p.Name = v
	}
	if v := raw["description"]; v != "" {
		p.Description = v
	}
	if v := raw["composition"]; v != "" {
		p.Composition = v
	}
	if v := raw["image_url"]; v != "" {
		p.ImageURL = v
	}
	if v := raw["currency"]; v != "" {
		p.Currency = v
	}
	if v := raw["price"]; v != "" {
		price, err := decimal.NewFromString(v)
		if err == nil {
			p.Price = price
		}
	}

	if p.Name == "" {
		return p, fmt.Errorf("product has no name")
	}

	return p, nil
}
