package postgres_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository/postgres"
)

func TestTenantRepository_CreateAndGet(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewTenantRepository(testPool)

	tenant := &domain.Tenant{
		ID:       uuid.New(),
		Slug:     "beer-shop-" + uuid.New().String()[:8],
		Name:     "Beer Shop",
		IsActive: true,
		LLMConfig: domain.LLMConfig{
			Provider: "deepseek",
			Model:    "deepseek-chat",
		},
		Settings: domain.DefaultTenantSettings(),
	}

	require.NoError(t, repo.Create(ctx, tenant))

	got, err := repo.GetByID(ctx, tenant.ID)
	require.NoError(t, err)
	assert.Equal(t, tenant.Slug, got.Slug)
	assert.Equal(t, tenant.Name, got.Name)
	assert.Equal(t, "deepseek", got.LLMConfig.Provider)
	assert.Equal(t, 10, got.Settings.FeedbackEveryN)
}

func TestTenantRepository_GetBySlug(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewTenantRepository(testPool)

	slug := "slug-test-" + uuid.New().String()[:8]
	tenant := &domain.Tenant{
		ID: uuid.New(), Slug: slug, Name: "Test", IsActive: true,
		Settings: domain.DefaultTenantSettings(),
	}
	require.NoError(t, repo.Create(ctx, tenant))

	got, err := repo.GetBySlug(ctx, slug)
	require.NoError(t, err)
	assert.Equal(t, tenant.ID, got.ID)
}

func TestTenantRepository_GetByID_NotFound(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewTenantRepository(testPool)

	_, err := repo.GetByID(ctx, uuid.New())
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestTenantRepository_Update(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewTenantRepository(testPool)

	tenant := &domain.Tenant{
		ID: uuid.New(), Slug: "upd-" + uuid.New().String()[:8],
		Name: "Original", IsActive: true,
		Settings: domain.DefaultTenantSettings(),
	}
	require.NoError(t, repo.Create(ctx, tenant))

	tenant.Name = "Updated Name"
	tenant.SystemPrompt = "New prompt"
	require.NoError(t, repo.Update(ctx, tenant))

	got, err := repo.GetByID(ctx, tenant.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated Name", got.Name)
	assert.Equal(t, "New prompt", got.SystemPrompt)
}

func TestTenantRepository_ListActive(t *testing.T) {
	ctx := context.Background()
	repo := postgres.NewTenantRepository(testPool)

	active := &domain.Tenant{
		ID: uuid.New(), Slug: "active-" + uuid.New().String()[:8],
		Name: "Active", IsActive: true,
		Settings: domain.DefaultTenantSettings(),
	}
	inactive := &domain.Tenant{
		ID: uuid.New(), Slug: "inactive-" + uuid.New().String()[:8],
		Name: "Inactive", IsActive: false,
		Settings: domain.DefaultTenantSettings(),
	}
	require.NoError(t, repo.Create(ctx, active))
	require.NoError(t, repo.Create(ctx, inactive))

	list, err := repo.ListActive(ctx)
	require.NoError(t, err)

	ids := make(map[uuid.UUID]bool)
	for _, t := range list {
		ids[t.ID] = true
	}
	assert.True(t, ids[active.ID])
	assert.False(t, ids[inactive.ID])
}
