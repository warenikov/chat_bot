package mocks

import (
	"context"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/warenikov/chat_bot/internal/domain"
)

// ProductRepository is a mock implementation of repository.ProductRepository.
type ProductRepository struct {
	mock.Mock
}

func (m *ProductRepository) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Product, error) {
	args := m.Called(ctx, tenantID, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Product), args.Error(1)
}

func (m *ProductRepository) Create(ctx context.Context, p *domain.Product) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func (m *ProductRepository) Update(ctx context.Context, p *domain.Product) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func (m *ProductRepository) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	args := m.Called(ctx, tenantID, id)
	return args.Error(0)
}

func (m *ProductRepository) List(ctx context.Context, tenantID uuid.UUID, filter domain.ProductFilter) (domain.SearchResult, error) {
	args := m.Called(ctx, tenantID, filter)
	return args.Get(0).(domain.SearchResult), args.Error(1)
}

func (m *ProductRepository) BulkUpsert(ctx context.Context, tenantID uuid.UUID, products []domain.Product) error {
	args := m.Called(ctx, tenantID, products)
	return args.Error(0)
}

func (m *ProductRepository) SearchFTS(ctx context.Context, tenantID uuid.UUID, query string, limit int) ([]domain.Product, error) {
	args := m.Called(ctx, tenantID, query, limit)
	return args.Get(0).([]domain.Product), args.Error(1)
}
