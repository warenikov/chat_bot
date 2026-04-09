package worker

import (
	"context"
	"log/slog"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository"
	"github.com/warenikov/chat_bot/internal/service"
)

// FeedbackWorker polls for users who should receive a feedback request and sends it via Telegram.
type FeedbackWorker struct {
	tenantRepo repository.TenantRepository
	userRepo   repository.UserRepository
	userSvc    service.UserService
}

// NewFeedbackWorker creates a new FeedbackWorker.
func NewFeedbackWorker(
	tenantRepo repository.TenantRepository,
	userRepo repository.UserRepository,
	userSvc service.UserService,
) *FeedbackWorker {
	return &FeedbackWorker{
		tenantRepo: tenantRepo,
		userRepo:   userRepo,
		userSvc:    userSvc,
	}
}

// Run polls all active tenants and sends feedback messages to eligible users.
func (w *FeedbackWorker) Run(ctx context.Context) {
	tenants, err := w.tenantRepo.ListActive(ctx)
	if err != nil {
		slog.Error("feedback: list tenants", "err", err)
		return
	}

	for _, t := range tenants {
		if t.TelegramBotToken == "" {
			continue
		}
		w.processTenant(ctx, t)
	}
}

func (w *FeedbackWorker) processTenant(ctx context.Context, t domain.Tenant) {
	botAPI, err := tgbotapi.NewBotAPI(t.TelegramBotToken)
	if err != nil {
		slog.Warn("feedback: create bot api", "tenant", t.Slug, "err", err)
		return
	}

	users, _, err := w.userRepo.List(ctx, t.ID, 200, 0)
	if err != nil {
		slog.Error("feedback: list users", "tenant", t.Slug, "err", err)
		return
	}

	for _, u := range users {
		if !w.userSvc.ShouldRequestFeedback(&u, t.Settings.FeedbackEveryN) {
			continue
		}
		w.sendFeedbackRequest(botAPI, u)
	}
}

func (w *FeedbackWorker) sendFeedbackRequest(bot *tgbotapi.BotAPI, u domain.User) {
	name := u.FirstName
	if name == "" {
		name = "друг"
	}

	text := "Привет, " + name + "! Как вам наш ассистент? Буду рад вашему отзыву 🙂"

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("👍 Отлично", "feedback:positive"),
			tgbotapi.NewInlineKeyboardButtonData("👎 Есть замечания", "feedback:negative"),
		),
	)

	msg := tgbotapi.NewMessage(u.TelegramID, text)
	msg.ReplyMarkup = keyboard

	if _, err := bot.Send(msg); err != nil {
		slog.Warn("feedback: send message", "user_id", u.ID, "telegram_id", u.TelegramID, "err", err)
	} else {
		slog.Info("feedback: sent", "user_id", u.ID)
	}
}
