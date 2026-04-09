package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository/mocks"
	"github.com/warenikov/chat_bot/internal/service"
)

func TestProductService_Get_Success(t *testing.T) {
	repo := &mocks.ProductRepository{}
	ctx := context.Background()
	tenantID := uuid.New()
	productID := uuid.New()

	expected := &domain.Product{ID: productID, TenantID: tenantID, Name: "Beer"}
	repo.On("GetByID", ctx, tenantID, productID).Return(expected, nil)

	svc := service.NewProductService(repo)
	p, err := svc.Get(ctx, tenantID, productID)

	require.NoError(t, err)
	assert.Equal(t, expected, p)
	repo.AssertExpectations(t)
}

func TestProductService_Get_NotFound(t *testing.T) {
	repo := &mocks.ProductRepository{}
	ctx := context.Background()
	tenantID := uuid.New()
	productID := uuid.New()

	repo.On("GetByID", ctx, tenantID, productID).Return(nil, domain.ErrNotFound)

	svc := service.NewProductService(repo)
	_, err := svc.Get(ctx, tenantID, productID)

	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestProductService_Create_SetsDefaults(t *testing.T) {
	repo := &mocks.ProductRepository{}
	ctx := context.Background()
	tenantID := uuid.New()

	repo.On("Create", ctx, mockAnything).Return(nil)

	svc := service.NewProductService(repo)
	p := &domain.Product{Name: "IPA Beer"}
	err := svc.Create(ctx, tenantID, p)

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, p.ID)
	assert.Equal(t, tenantID, p.TenantID)
	assert.Equal(t, "RUB", p.Currency)
}

func TestProductService_Create_PreservesExistingCurrency(t *testing.T) {
	repo := &mocks.ProductRepository{}
	ctx := context.Background()
	tenantID := uuid.New()

	repo.On("Create", ctx, mockAnything).Return(nil)

	svc := service.NewProductService(repo)
	p := &domain.Product{Name: "Toy", Currency: "USD"}
	err := svc.Create(ctx, tenantID, p)

	require.NoError(t, err)
	assert.Equal(t, "USD", p.Currency)
}

func TestProductService_Update_NotFound(t *testing.T) {
	repo := &mocks.ProductRepository{}
	ctx := context.Background()
	tenantID := uuid.New()
	productID := uuid.New()

	repo.On("GetByID", ctx, tenantID, productID).Return(nil, domain.ErrNotFound)

	svc := service.NewProductService(repo)
	err := svc.Update(ctx, tenantID, &domain.Product{ID: productID})

	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestProductService_Update_Success(t *testing.T) {
	repo := &mocks.ProductRepository{}
	ctx := context.Background()
	tenantID := uuid.New()
	productID := uuid.New()

	existing := &domain.Product{ID: productID, TenantID: tenantID, Name: "Old Name"}
	updated := &domain.Product{ID: productID, Name: "New Name"}

	repo.On("GetByID", ctx, tenantID, productID).Return(existing, nil)
	repo.On("Update", ctx, updated).Return(nil)

	svc := service.NewProductService(repo)
	err := svc.Update(ctx, tenantID, updated)

	require.NoError(t, err)
	assert.Equal(t, tenantID, updated.TenantID)
}

func TestProductService_Delete_Success(t *testing.T) {
	repo := &mocks.ProductRepository{}
	ctx := context.Background()
	tenantID := uuid.New()
	productID := uuid.New()

	existing := &domain.Product{ID: productID, TenantID: tenantID}
	repo.On("GetByID", ctx, tenantID, productID).Return(existing, nil)
	repo.On("Delete", ctx, tenantID, productID).Return(nil)

	svc := service.NewProductService(repo)
	err := svc.Delete(ctx, tenantID, productID)

	require.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestProductService_Delete_NotFound(t *testing.T) {
	repo := &mocks.ProductRepository{}
	ctx := context.Background()
	tenantID, productID := uuid.New(), uuid.New()

	repo.On("GetByID", ctx, tenantID, productID).Return(nil, domain.ErrNotFound)

	svc := service.NewProductService(repo)
	err := svc.Delete(ctx, tenantID, productID)

	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestProductService_BulkImport_SetsDefaults(t *testing.T) {
	repo := &mocks.ProductRepository{}
	ctx := context.Background()
	tenantID := uuid.New()

	products := []domain.Product{
		{Name: "Beer 1"},
		{Name: "Beer 2", Currency: "USD"},
	}

	repo.On("BulkUpsert", ctx, tenantID, mockAnything).Return(nil)

	svc := service.NewProductService(repo)
	err := svc.BulkImport(ctx, tenantID, products)

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, products[0].ID)
	assert.Equal(t, "RUB", products[0].Currency)
	assert.Equal(t, "USD", products[1].Currency)
}

func TestProductService_List_DefaultLimit(t *testing.T) {
	repo := &mocks.ProductRepository{}
	ctx := context.Background()
	tenantID := uuid.New()

	repo.On("List", ctx, tenantID, mockAnything).Return(domain.SearchResult{}, nil)

	svc := service.NewProductService(repo)
	_, err := svc.List(ctx, tenantID, domain.ProductFilter{Limit: 0})

	require.NoError(t, err)
	// Verify the repo was called with Limit=20
	call := repo.Calls[0]
	filter := call.Arguments[2].(domain.ProductFilter)
	assert.Equal(t, 20, filter.Limit)
}

func TestProductService_SearchForAI_DefaultLimit(t *testing.T) {
	repo := &mocks.ProductRepository{}
	ctx := context.Background()
	tenantID := uuid.New()

	products := []domain.Product{
		{ID: uuid.New(), Name: "IPA", Price: decimal.NewFromInt(100)},
	}
	repo.On("SearchFTS", ctx, tenantID, "ipa beer", 15).Return(products, nil)

	svc := service.NewProductService(repo)
	result, err := svc.SearchForAI(ctx, tenantID, "ipa beer", 0)

	require.NoError(t, err)
	assert.Len(t, result, 1)
	repo.AssertExpectations(t)
}

func TestProductService_SearchForAI_CustomLimit(t *testing.T) {
	repo := &mocks.ProductRepository{}
	ctx := context.Background()
	tenantID := uuid.New()

	repo.On("SearchFTS", ctx, tenantID, "toys", 5).Return([]domain.Product{}, nil)

	svc := service.NewProductService(repo)
	_, err := svc.SearchForAI(ctx, tenantID, "toys", 5)

	require.NoError(t, err)
	repo.AssertExpectations(t)
}
