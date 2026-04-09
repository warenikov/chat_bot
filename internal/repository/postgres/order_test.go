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

func TestOrderRepository_CreateAndGet(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	user := newTestUser(t, ctx, tenant.ID)
	productRepo := postgres.NewProductRepository(testPool)
	orderRepo := postgres.NewOrderRepository(testPool)

	p := newTestProduct(tenant.ID, "Order Beer")
	require.NoError(t, productRepo.Create(ctx, p))

	order := &domain.Order{
		ID:          uuid.New(),
		TenantID:    tenant.ID,
		UserID:      user.ID,
		Status:      domain.OrderStatusInterest,
		TotalAmount: decimal.NewFromInt(300),
		Currency:    "RUB",
		Items: []domain.OrderItem{
			{ID: uuid.New(), ProductID: p.ID, Quantity: 3, Price: decimal.NewFromInt(100)},
		},
	}
	require.NoError(t, orderRepo.Create(ctx, order))

	got, err := orderRepo.GetByID(ctx, tenant.ID, order.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.OrderStatusInterest, got.Status)
	assert.Equal(t, "300", got.TotalAmount.String())
	assert.Len(t, got.Items, 1)
	assert.Equal(t, 3, got.Items[0].Quantity)
}

func TestOrderRepository_GetByID_NotFound(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewOrderRepository(testPool)

	_, err := repo.GetByID(ctx, tenant.ID, uuid.New())
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestOrderRepository_UpdateStatus(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	user := newTestUser(t, ctx, tenant.ID)
	repo := postgres.NewOrderRepository(testPool)

	order := &domain.Order{
		ID:       uuid.New(),
		TenantID: tenant.ID,
		UserID:   user.ID,
		Status:   domain.OrderStatusPending,
		Currency: "RUB",
	}
	require.NoError(t, repo.Create(ctx, order))
	require.NoError(t, repo.UpdateStatus(ctx, order.ID, domain.OrderStatusConfirmed))

	got, err := repo.GetByID(ctx, tenant.ID, order.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.OrderStatusConfirmed, got.Status)
}

func TestOrderRepository_List_FilterByStatus(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	user := newTestUser(t, ctx, tenant.ID)
	repo := postgres.NewOrderRepository(testPool)

	for i := range 3 {
		o := &domain.Order{
			ID: uuid.New(), TenantID: tenant.ID, UserID: user.ID,
			Status: domain.OrderStatusInterest, Currency: "RUB",
		}
		if i == 2 {
			o.Status = domain.OrderStatusConfirmed
		}
		require.NoError(t, repo.Create(ctx, o))
	}

	interests, total, err := repo.List(ctx, tenant.ID, domain.OrderStatusInterest, 10, 0)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(interests), 2)
	assert.GreaterOrEqual(t, total, 2)
	for _, o := range interests {
		assert.Equal(t, domain.OrderStatusInterest, o.Status)
	}
}
