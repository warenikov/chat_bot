package bot

import (
	"context"
	"log/slog"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/service"
)

// Context keys for passing request-scoped values.
type contextKey int

const (
	contextKeyUser contextKey = iota
)

// UserFromContext retrieves the resolved user from context.
func UserFromContext(ctx context.Context) *domain.User {
	u, _ := ctx.Value(contextKeyUser).(*domain.User)
	return u
}

// middlewareFunc is a function that can enrich a context or short-circuit handling.
type middlewareFunc func(ctx context.Context, bot *tgbotapi.BotAPI, update tgbotapi.Update, tenant *domain.Tenant) (context.Context, bool)

// upsertUserMiddleware resolves or creates the Telegram user and increments their interaction counter.
func upsertUserMiddleware(userSvc service.UserService) middlewareFunc {
	return func(ctx context.Context, bot *tgbotapi.BotAPI, update tgbotapi.Update, tenant *domain.Tenant) (context.Context, bool) {
		from := messageFrom(update)
		if from == nil {
			// No sender info — ignore silently.
			return ctx, false
		}

		user, err := userSvc.GetOrCreate(ctx, tenant.ID, from.ID, from.UserName, from.FirstName, from.LastName)
		if err != nil {
			slog.Error("upsert user failed", "tenant_id", tenant.ID, "telegram_id", from.ID, "err", err)
			return ctx, false
		}

		if err := userSvc.IncrementInteraction(ctx, user.ID); err != nil {
			slog.Warn("increment interaction failed", "user_id", user.ID, "err", err)
		}
		// Reflect incremented count locally so ShouldRequestFeedback works correctly.
		user.InteractionCount++

		ctx = context.WithValue(ctx, contextKeyUser, user)
		return ctx, true
	}
}

// messageFrom extracts the sender User from any supported update type.
func messageFrom(update tgbotapi.Update) *tgbotapi.User {
	switch {
	case update.Message != nil:
		return update.Message.From
	case update.CallbackQuery != nil:
		return update.CallbackQuery.From
	default:
		return nil
	}
}
