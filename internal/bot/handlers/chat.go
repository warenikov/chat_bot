package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/llm"
	"github.com/warenikov/chat_bot/internal/service"
)

// ChatHandler processes text messages via the RAG pipeline.
type ChatHandler struct {
	chatSvc service.ChatService
	llmFact *llm.Factory
}

// NewChatHandler creates a new ChatHandler.
func NewChatHandler(chatSvc service.ChatService, llmFact *llm.Factory) *ChatHandler {
	return &ChatHandler{chatSvc: chatSvc, llmFact: llmFact}
}

// Handle processes an incoming text message and sends an AI response.
func (h *ChatHandler) Handle(ctx context.Context, bot *tgbotapi.BotAPI, update tgbotapi.Update, tenant *domain.Tenant, user *domain.User) {
	if update.Message == nil || strings.TrimSpace(update.Message.Text) == "" {
		return
	}

	chatID := update.Message.Chat.ID

	// Build LLM provider for this tenant.
	provider, err := h.llmFact.Build(tenant.LLMConfig)
	if err != nil {
		slog.Error("failed to build LLM provider", "tenant_id", tenant.ID, "err", err)
		sendText(bot, chatID, "Сервис временно недоступен. Попробуйте позже.")
		return
	}

	// Send typing action while processing.
	typingAction := tgbotapi.NewChatAction(chatID, tgbotapi.ChatTyping)
	_, _ = bot.Send(typingAction)

	resp, err := h.chatSvc.ProcessMessage(ctx, service.ChatMessageRequest{
		TenantID:     tenant.ID,
		UserID:       user.ID,
		Text:         update.Message.Text,
		SystemPrompt: tenant.SystemPrompt,
		TasteProfile: user.TasteProfile,
		Settings:     tenant.Settings,
		LLMProvider:  provider,
	})
	if err != nil {
		slog.Error("chat service error", "tenant_id", tenant.ID, "user_id", user.ID, "err", err)
		sendText(bot, chatID, "Не удалось получить ответ. Попробуйте ещё раз.")
		return
	}

	// Send the main response.
	sendText(bot, chatID, resp.Text)

	// Send product cards if any were found.
	if len(resp.Products) > 0 {
		sendProductCards(bot, chatID, resp.Products)
	}
}

// sendProductCards sends a compact list of recommended products.
func sendProductCards(bot *tgbotapi.BotAPI, chatID int64, products []domain.Product) {
	const maxCards = 5
	if len(products) > maxCards {
		products = products[:maxCards]
	}

	var sb strings.Builder
	sb.WriteString("📦 *Рекомендую обратить внимание:*\n\n")
	for i, p := range products {
		sb.WriteString(fmt.Sprintf("%d\\. *%s*", i+1, escapeMarkdown(p.Name)))
		if !p.Price.IsZero() {
			sb.WriteString(fmt.Sprintf(" — %s %s", p.Price.String(), p.Currency))
		}
		if p.Description != "" {
			desc := p.Description
			if len(desc) > 100 {
				desc = desc[:100] + "..."
			}
			sb.WriteString(fmt.Sprintf("\n_%s_", escapeMarkdown(desc)))
		}
		sb.WriteString("\n\n")
	}

	msg := tgbotapi.NewMessage(chatID, sb.String())
	msg.ParseMode = tgbotapi.ModeMarkdownV2
	if _, err := bot.Send(msg); err != nil {
		slog.Warn("failed to send product cards", "chat_id", chatID, "err", err)
	}
}

// sendText sends a plain text message.
func sendText(bot *tgbotapi.BotAPI, chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	if _, err := bot.Send(msg); err != nil {
		slog.Warn("failed to send message", "chat_id", chatID, "err", err)
	}
}

// escapeMarkdown escapes special characters for MarkdownV2.
func escapeMarkdown(s string) string {
	replacer := strings.NewReplacer(
		".", "\\.",
		"-", "\\-",
		"_", "\\_",
		"*", "\\*",
		"[", "\\[",
		"]", "\\]",
		"(", "\\(",
		")", "\\)",
		"~", "\\~",
		"`", "\\`",
		">", "\\>",
		"#", "\\#",
		"+", "\\+",
		"=", "\\=",
		"|", "\\|",
		"{", "\\{",
		"}", "\\}",
		"!", "\\!",
	)
	return replacer.Replace(s)
}
