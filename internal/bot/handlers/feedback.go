package handlers

import (
	"context"
	"log/slog"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/warenikov/chat_bot/internal/domain"
)

// FeedbackHandler sends a feedback request to the user.
type FeedbackHandler struct{}

// NewFeedbackHandler creates a new FeedbackHandler.
func NewFeedbackHandler() *FeedbackHandler {
	return &FeedbackHandler{}
}

// Ask sends a feedback request message with inline buttons.
func (h *FeedbackHandler) Ask(_ context.Context, bot *tgbotapi.BotAPI, chatID int64, user *domain.User) {
	name := user.FirstName
	if name == "" {
		name = "друг"
	}

	text := "Привет, " + name + "! Как вам общение со мной? Буду рад узнать ваше мнение 🙂"

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("👍 Отлично", "feedback:positive"),
			tgbotapi.NewInlineKeyboardButtonData("👎 Есть замечания", "feedback:negative"),
		),
	)

	msg := tgbotapi.NewMessage(chatID, text)
	msg.ReplyMarkup = keyboard

	if _, err := bot.Send(msg); err != nil {
		slog.Warn("failed to send feedback request", "chat_id", chatID, "err", err)
	}
}

// HandleCallback processes the feedback inline button callback.
func (h *FeedbackHandler) HandleCallback(_ context.Context, bot *tgbotapi.BotAPI, query *tgbotapi.CallbackQuery) {
	var reply string
	switch query.Data {
	case "feedback:positive":
		reply = "Спасибо за оценку! Рад помочь 😊"
	case "feedback:negative":
		reply = "Спасибо за честность! Мы стараемся становиться лучше 🙏"
	default:
		return
	}

	// Acknowledge the callback.
	callback := tgbotapi.NewCallback(query.ID, "")
	_, _ = bot.Request(callback)

	if query.Message != nil {
		sendText(bot, query.Message.Chat.ID, reply)
	}
}
