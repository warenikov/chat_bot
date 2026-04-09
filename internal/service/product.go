package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository"
)

// ProductService handles product catalog operations.
type ProductService interface {
	Get(ctx context.Context, tenantID, id uuid.UUID) (*domain.Product, error)
	List(ctx context.Context, tenantID uuid.UUID, filter domain.ProductFilter) (domain.SearchResult, error)
	Create(ctx context.Context, tenantID uuid.UUID, p *domain.Product) error
	Update(ctx context.Context, tenantID uuid.UUID, p *domain.Product) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
	BulkImport(ctx context.Context, tenantID uuid.UUID, products []domain.Product) error
	// SearchForAI returns up to limit products matching query for LLM context injection.
	SearchForAI(ctx context.Context, tenantID uuid.UUID, query string, limit int) ([]domain.Product, error)
}

type productService struct {
	repo repository.ProductRepository
}

// NewProductService creates a new ProductService.
func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo: repo}
}

func (s *productService) Get(ctx context.Context, tenantID, id uuid.UUID) (*domain.Product, error) {
	p, err := s.repo.GetByID(ctx, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get product: %w", err)
	}
	return p, nil
}

func (s *productService) List(ctx context.Context, tenantID uuid.UUID, filter domain.ProductFilter) (domain.SearchResult, error) {
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	result, err := s.repo.List(ctx, tenantID, filter)
	if err != nil {
		return domain.SearchResult{}, fmt.Errorf("list products: %w", err)
	}
	return result, nil
}

func (s *productService) Create(ctx context.Context, tenantID uuid.UUID, p *domain.Product) error {
	p.ID = uuid.New()
	p.TenantID = tenantID
	if p.Currency == "" {
		p.Currency = "RUB"
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return fmt.Errorf("create product: %w", err)
	}
	return nil
}

func (s *productService) Update(ctx context.Context, tenantID uuid.UUID, p *domain.Product) error {
	existing, err := s.repo.GetByID(ctx, tenantID, p.ID)
	if err != nil {
		return fmt.Errorf("get product for update: %w", err)
	}
	p.TenantID = existing.TenantID
	if err := s.repo.Update(ctx, p); err != nil {
		return fmt.Errorf("update product: %w", err)
	}
	return nil
}

func (s *productService) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	if _, err := s.repo.GetByID(ctx, tenantID, id); err != nil {
		return fmt.Errorf("get product for delete: %w", err)
	}
	if err := s.repo.Delete(ctx, tenantID, id); err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	return nil
}

func (s *productService) BulkImport(ctx context.Context, tenantID uuid.UUID, products []domain.Product) error {
	for i := range products {
		if products[i].ID == uuid.Nil {
			products[i].ID = uuid.New()
		}
		products[i].TenantID = tenantID
		if products[i].Currency == "" {
			products[i].Currency = "RUB"
		}
	}
	if err := s.repo.BulkUpsert(ctx, tenantID, products); err != nil {
		return fmt.Errorf("bulk import: %w", err)
	}
	return nil
}

func (s *productService) SearchForAI(ctx context.Context, tenantID uuid.UUID, query string, limit int) ([]domain.Product, error) {
	if limit <= 0 {
		limit = 15
	}
	products, err := s.repo.SearchFTS(ctx, tenantID, query, limit)
	if err != nil {
		return nil, fmt.Errorf("search for AI: %w", err)
	}
	return products, nil
}
