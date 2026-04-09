package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository/mocks"
	"github.com/warenikov/chat_bot/internal/service"
)

func TestUserService_GetOrCreate_ExistingUser(t *testing.T) {
	repo := &mocks.UserRepository{}
	ctx := context.Background()
	tenantID := uuid.New()

	existing := &domain.User{ID: uuid.New(), TenantID: tenantID, TelegramID: 12345}
	repo.On("GetByTelegramID", ctx, tenantID, int64(12345)).Return(existing, nil)

	svc := service.NewUserService(repo)
	u, err := svc.GetOrCreate(ctx, tenantID, 12345, "alex", "Alex", "W")

	require.NoError(t, err)
	assert.Equal(t, existing.ID, u.ID)
	repo.AssertExpectations(t)
}

func TestUserService_GetOrCreate_NewUser(t *testing.T) {
	repo := &mocks.UserRepository{}
	ctx := context.Background()
	tenantID := uuid.New()

	repo.On("GetByTelegramID", ctx, tenantID, int64(99999)).Return(nil, domain.ErrNotFound)
	repo.On("Upsert", ctx, mockAnything).Return(nil)

	svc := service.NewUserService(repo)
	u, err := svc.GetOrCreate(ctx, tenantID, 99999, "newuser", "New", "User")

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, u.ID)
	assert.Equal(t, int64(99999), u.TelegramID)
	assert.Equal(t, "newuser", u.Username)
	repo.AssertExpectations(t)
}

func TestUserService_ShouldRequestFeedback(t *testing.T) {
	svc := service.NewUserService(nil)

	cases := []struct {
		name           string
		interactionCnt int
		everyN         int
		expected       bool
	}{
		{"exactly at threshold", 10, 10, true},
		{"multiple of threshold", 20, 10, true},
		{"not at threshold", 11, 10, false},
		{"zero interactions", 0, 10, false},
		{"disabled (everyN=0)", 10, 0, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			user := &domain.User{InteractionCount: tc.interactionCnt}
			result := svc.ShouldRequestFeedback(user, tc.everyN)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestUserService_IncrementInteraction(t *testing.T) {
	repo := &mocks.UserRepository{}
	ctx := context.Background()
	userID := uuid.New()

	repo.On("IncrementInteractionCount", ctx, userID).Return(nil)

	svc := service.NewUserService(repo)
	err := svc.IncrementInteraction(ctx, userID)

	require.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestUserService_UpdateTasteProfile(t *testing.T) {
	repo := &mocks.UserRepository{}
	ctx := context.Background()
	userID := uuid.New()

	repo.On("UpdateTasteProfile", ctx, userID, "Любит IPA и стауты").Return(nil)

	svc := service.NewUserService(repo)
	err := svc.UpdateTasteProfile(ctx, userID, "Любит IPA и стауты")

	require.NoError(t, err)
	repo.AssertExpectations(t)
}
