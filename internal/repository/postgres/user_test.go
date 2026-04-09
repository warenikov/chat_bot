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

func TestUserRepository_UpsertAndGet(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewUserRepository(testPool)

	user := &domain.User{
		ID:         uuid.New(),
		TenantID:   tenant.ID,
		TelegramID: 100001,
		Username:   "testuser",
		FirstName:  "Test",
		LastName:   "User",
	}
	require.NoError(t, repo.Upsert(ctx, user))

	got, err := repo.GetByTelegramID(ctx, tenant.ID, 100001)
	require.NoError(t, err)
	assert.Equal(t, user.ID, got.ID)
	assert.Equal(t, "testuser", got.Username)
}

func TestUserRepository_Upsert_UpdatesOnConflict(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewUserRepository(testPool)

	tgID := int64(200001 + uuid.New().ID())
	user := &domain.User{
		ID: uuid.New(), TenantID: tenant.ID,
		TelegramID: tgID, Username: "old",
	}
	require.NoError(t, repo.Upsert(ctx, user))

	// Second upsert with same telegram_id — should update username.
	user2 := &domain.User{
		ID: uuid.New(), TenantID: tenant.ID,
		TelegramID: tgID, Username: "new",
	}
	require.NoError(t, repo.Upsert(ctx, user2))

	got, err := repo.GetByTelegramID(ctx, tenant.ID, tgID)
	require.NoError(t, err)
	assert.Equal(t, "new", got.Username)
}

func TestUserRepository_GetByTelegramID_NotFound(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewUserRepository(testPool)

	_, err := repo.GetByTelegramID(ctx, tenant.ID, 999999999)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestUserRepository_IncrementInteractionCount(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewUserRepository(testPool)

	user := &domain.User{
		ID: uuid.New(), TenantID: tenant.ID,
		TelegramID: int64(300001 + uuid.New().ID()),
	}
	require.NoError(t, repo.Upsert(ctx, user))

	require.NoError(t, repo.IncrementInteractionCount(ctx, user.ID))
	require.NoError(t, repo.IncrementInteractionCount(ctx, user.ID))

	got, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, 2, got.InteractionCount)
}

func TestUserRepository_UpdateTasteProfile(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewUserRepository(testPool)

	user := &domain.User{
		ID: uuid.New(), TenantID: tenant.ID,
		TelegramID: int64(400001 + uuid.New().ID()),
	}
	require.NoError(t, repo.Upsert(ctx, user))

	profile := "Любит тёмное пиво и стауты"
	require.NoError(t, repo.UpdateTasteProfile(ctx, user.ID, profile))

	got, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, profile, got.TasteProfile)
}

func TestUserRepository_List_Pagination(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	repo := postgres.NewUserRepository(testPool)

	base := int64(500001 + uuid.New().ID())
	for i := range 4 {
		u := &domain.User{
			ID: uuid.New(), TenantID: tenant.ID,
			TelegramID: base + int64(i),
		}
		require.NoError(t, repo.Upsert(ctx, u))
	}

	users, total, err := repo.List(ctx, tenant.ID, 2, 0)
	require.NoError(t, err)
	assert.Len(t, users, 2)
	assert.GreaterOrEqual(t, total, 4)
}
