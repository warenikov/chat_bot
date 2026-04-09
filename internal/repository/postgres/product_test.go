package postgres_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository/postgres"
)

func newTestProduct(tenantID uuid.UUID, name string) *domain.Product {
	return &domain.Product{
		ID:          uuid.New(),
		TenantID:    tenantID,
		ExternalID:  uuid.New().String()[:12],
		Name:        name,
		Description: name + " описание",
		Price:       decimal.NewFromInt(100),
		Currency:    "RUB",
		IsAvailable: true,
		Attributes:  map[string]any{"style": "lager"},
	}
}

func TestProductRepository_CreateAndGet(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewProductRepository(testPool)

	p := newTestProduct(tenant.ID, "Балтика 7")
	require.NoError(t, repo.Create(ctx, p))

	got, err := repo.GetByID(ctx, tenant.ID, p.ID)
	require.NoError(t, err)
	assert.Equal(t, p.Name, got.Name)
	assert.Equal(t, "lager", got.Attributes["style"])
	assert.Equal(t, "RUB", got.Currency)
}

func TestProductRepository_GetByID_NotFound(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewProductRepository(testPool)

	_, err := repo.GetByID(ctx, tenant.ID, uuid.New())
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestProductRepository_GetByID_WrongTenant(t *testing.T) {
	ctx := context.Background()
	tenant1 := newTestTenant(t, ctx)
	tenant2 := newTestTenant(t, ctx)
	repo := postgres.NewProductRepository(testPool)

	p := newTestProduct(tenant1.ID, "Пиво")
	require.NoError(t, repo.Create(ctx, p))

	_, err := repo.GetByID(ctx, tenant2.ID, p.ID)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestProductRepository_Update(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewProductRepository(testPool)

	p := newTestProduct(tenant.ID, "Old Name")
	require.NoError(t, repo.Create(ctx, p))

	p.Name = "New Name"
	p.Price = decimal.NewFromInt(200)
	require.NoError(t, repo.Update(ctx, p))

	got, err := repo.GetByID(ctx, tenant.ID, p.ID)
	require.NoError(t, err)
	assert.Equal(t, "New Name", got.Name)
	assert.Equal(t, "200", got.Price.String())
}

func TestProductRepository_Delete(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewProductRepository(testPool)

	p := newTestProduct(tenant.ID, "Delete Me")
	require.NoError(t, repo.Create(ctx, p))
	require.NoError(t, repo.Delete(ctx, tenant.ID, p.ID))

	_, err := repo.GetByID(ctx, tenant.ID, p.ID)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestProductRepository_List_Pagination(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewProductRepository(testPool)

	for i := range 5 {
		p := newTestProduct(tenant.ID, "Product "+string(rune('A'+i)))
		require.NoError(t, repo.Create(ctx, p))
	}

	result, err := repo.List(ctx, tenant.ID, domain.ProductFilter{Limit: 3, Offset: 0})
	require.NoError(t, err)
	assert.Len(t, result.Products, 3)
	assert.GreaterOrEqual(t, result.Total, 5)
}

func TestProductRepository_BulkUpsert(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewProductRepository(testPool)

	products := []domain.Product{
		*newTestProduct(tenant.ID, "Bulk 1"),
		*newTestProduct(tenant.ID, "Bulk 2"),
		*newTestProduct(tenant.ID, "Bulk 3"),
	}
	require.NoError(t, repo.BulkUpsert(ctx, tenant.ID, products))

	// Upsert again with updated name — should update, not duplicate.
	products[0].Name = "Bulk 1 Updated"
	require.NoError(t, repo.BulkUpsert(ctx, tenant.ID, products))

	got, err := repo.GetByID(ctx, tenant.ID, products[0].ID)
	require.NoError(t, err)
	assert.Equal(t, "Bulk 1 Updated", got.Name)
}

func TestProductRepository_SearchFTS(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewProductRepository(testPool)

	ipa := newTestProduct(tenant.ID, "Светлое пиво ИПА")
	ipa.Description = "Индийский пейл эль с хмелевым ароматом"
	require.NoError(t, repo.Create(ctx, ipa))

	dark := newTestProduct(tenant.ID, "Тёмный стаут")
	dark.Description = "Насыщенный тёмный эль"
	require.NoError(t, repo.Create(ctx, dark))

	results, err := repo.SearchFTS(ctx, tenant.ID, "пиво ИПА", 10)
	require.NoError(t, err)
	require.NotEmpty(t, results)
	assert.Equal(t, ipa.ID, results[0].ID)
}
