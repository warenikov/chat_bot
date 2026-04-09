package bot

import (
	"context"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/warenikov/chat_bot/internal/domain"
	repomocks "github.com/warenikov/chat_bot/internal/repository/mocks"
	"github.com/warenikov/chat_bot/internal/service"
)

func TestUpsertUserMiddleware_NewUser(t *testing.T) {
	userRepo := &repomocks.UserRepository{}
	userSvc := service.NewUserService(userRepo)

	tenantID := uuid.New()
	tenant := &domain.Tenant{ID: tenantID, Settings: domain.DefaultTenantSettings()}

	// GetByTelegramID returns not found → creates user.
	userRepo.On("GetByTelegramID", mock.Anything, tenantID, int64(12345)).Return(nil, domain.ErrNotFound)
	userRepo.On("Upsert", mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
		return u.TelegramID == 12345 && u.TenantID == tenantID
	})).Return(nil)
	userRepo.On("IncrementInteractionCount", mock.Anything, mock.AnythingOfType("uuid.UUID")).Return(nil)

	update := tgbotapi.Update{
		Message: &tgbotapi.Message{
			From: &tgbotapi.User{
				ID:        12345,
				UserName:  "tester",
				FirstName: "Test",
				LastName:  "User",
			},
			Text: "Привет",
		},
	}

	mw := upsertUserMiddleware(userSvc)
	ctx, ok := mw(context.Background(), nil, update, tenant)

	assert.True(t, ok)
	user := UserFromContext(ctx)
	assert.NotNil(t, user)
	assert.Equal(t, int64(12345), user.TelegramID)
	assert.Equal(t, 1, user.InteractionCount)
}

func TestUpsertUserMiddleware_ExistingUser(t *testing.T) {
	userRepo := &repomocks.UserRepository{}
	userSvc := service.NewUserService(userRepo)

	tenantID := uuid.New()
	userID := uuid.New()
	tenant := &domain.Tenant{ID: tenantID}

	existing := &domain.User{
		ID:               userID,
		TenantID:         tenantID,
		TelegramID:       99999,
		InteractionCount: 5,
	}

	userRepo.On("GetByTelegramID", mock.Anything, tenantID, int64(99999)).Return(existing, nil)
	userRepo.On("IncrementInteractionCount", mock.Anything, userID).Return(nil)

	update := tgbotapi.Update{
		Message: &tgbotapi.Message{
			From: &tgbotapi.User{ID: 99999},
			Text: "Что есть?",
		},
	}

	mw := upsertUserMiddleware(userSvc)
	ctx, ok := mw(context.Background(), nil, update, tenant)

	assert.True(t, ok)
	user := UserFromContext(ctx)
	assert.NotNil(t, user)
	assert.Equal(t, 6, user.InteractionCount) // incremented locally
}

func TestUpsertUserMiddleware_NoSender(t *testing.T) {
	userRepo := &repomocks.UserRepository{}
	userSvc := service.NewUserService(userRepo)

	tenant := &domain.Tenant{ID: uuid.New()}

	// Update with no sender info.
	update := tgbotapi.Update{}

	mw := upsertUserMiddleware(userSvc)
	_, ok := mw(context.Background(), nil, update, tenant)

	assert.False(t, ok)
	userRepo.AssertNotCalled(t, "GetByTelegramID")
}

func TestMessageFrom(t *testing.T) {
	tgUser := &tgbotapi.User{ID: 42}

	t.Run("from message", func(t *testing.T) {
		u := messageFrom(tgbotapi.Update{Message: &tgbotapi.Message{From: tgUser}})
		assert.Equal(t, tgUser, u)
	})

	t.Run("from callback", func(t *testing.T) {
		u := messageFrom(tgbotapi.Update{CallbackQuery: &tgbotapi.CallbackQuery{From: tgUser}})
		assert.Equal(t, tgUser, u)
	})

	t.Run("unknown update type", func(t *testing.T) {
		u := messageFrom(tgbotapi.Update{})
		assert.Nil(t, u)
	})
}
