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

func newTestUser(t *testing.T, ctx context.Context, tenantID uuid.UUID) *domain.User {
	t.Helper()
	repo := postgres.NewUserRepository(testPool)
	u := &domain.User{
		ID:         uuid.New(),
		TenantID:   tenantID,
		TelegramID: int64(600001 + uuid.New().ID()),
	}
	require.NoError(t, repo.Upsert(ctx, u))
	return u
}

func TestDialogRepository_GetOrCreateActive_CreatesNew(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	user := newTestUser(t, ctx, tenant.ID)
	repo := postgres.NewDialogRepository(testPool)

	dialog, err := repo.GetOrCreateActive(ctx, tenant.ID, user.ID)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, dialog.ID)
	assert.True(t, dialog.IsActive)
}

func TestDialogRepository_GetOrCreateActive_ReturnsExisting(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	user := newTestUser(t, ctx, tenant.ID)
	repo := postgres.NewDialogRepository(testPool)

	d1, err := repo.GetOrCreateActive(ctx, tenant.ID, user.ID)
	require.NoError(t, err)

	d2, err := repo.GetOrCreateActive(ctx, tenant.ID, user.ID)
	require.NoError(t, err)

	assert.Equal(t, d1.ID, d2.ID, "should return same active dialog")
}

func TestDialogRepository_AddMessage_AndGetHistory(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	user := newTestUser(t, ctx, tenant.ID)
	repo := postgres.NewDialogRepository(testPool)

	dialog, err := repo.GetOrCreateActive(ctx, tenant.ID, user.ID)
	require.NoError(t, err)

	msgs := []domain.Message{
		{ID: uuid.New(), DialogID: dialog.ID, TenantID: tenant.ID, Role: domain.RoleUser, Content: "Привет"},
		{ID: uuid.New(), DialogID: dialog.ID, TenantID: tenant.ID, Role: domain.RoleAssistant, Content: "Здравствуйте!"},
		{ID: uuid.New(), DialogID: dialog.ID, TenantID: tenant.ID, Role: domain.RoleUser, Content: "Что порекомендуешь?"},
	}
	for _, m := range msgs {
		m := m
		require.NoError(t, repo.AddMessage(ctx, &m))
	}

	history, err := repo.GetHistory(ctx, dialog.ID, 10)
	require.NoError(t, err)
	require.Len(t, history, 3)

	// History must be oldest-first for LLM context.
	assert.Equal(t, "Привет", history[0].Content)
	assert.Equal(t, "Здравствуйте!", history[1].Content)
	assert.Equal(t, "Что порекомендуешь?", history[2].Content)
}

func TestDialogRepository_GetHistory_LimitRespected(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	user := newTestUser(t, ctx, tenant.ID)
	repo := postgres.NewDialogRepository(testPool)

	dialog, err := repo.GetOrCreateActive(ctx, tenant.ID, user.ID)
	require.NoError(t, err)

	for i := range 10 {
		m := &domain.Message{
			ID:       uuid.New(),
			DialogID: dialog.ID,
			TenantID: tenant.ID,
			Role:     domain.RoleUser,
			Content:  "msg " + string(rune('0'+i)),
		}
		require.NoError(t, repo.AddMessage(ctx, m))
	}

	history, err := repo.GetHistory(ctx, dialog.ID, 5)
	require.NoError(t, err)
	assert.Len(t, history, 5)
}

func TestDialogRepository_CloseDialog(t *testing.T) {
	ctx := context.Background()
	tenant := newTestTenant(t, ctx)
	user := newTestUser(t, ctx, tenant.ID)
	repo := postgres.NewDialogRepository(testPool)

	dialog, err := repo.GetOrCreateActive(ctx, tenant.ID, user.ID)
	require.NoError(t, err)

	require.NoError(t, repo.CloseDialog(ctx, dialog.ID))

	// After closing, GetOrCreateActive should create a new dialog.
	newDialog, err := repo.GetOrCreateActive(ctx, tenant.ID, user.ID)
	require.NoError(t, err)
	assert.NotEqual(t, dialog.ID, newDialog.ID)
}
