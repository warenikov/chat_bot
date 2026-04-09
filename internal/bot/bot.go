package bot

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/warenikov/chat_bot/internal/bot/handlers"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/llm"
	"github.com/warenikov/chat_bot/internal/repository"
	"github.com/warenikov/chat_bot/internal/service"
)

// Manager launches and manages one Telegram bot goroutine per active tenant.
type Manager struct {
	tenantRepo repository.TenantRepository
	userSvc    service.UserService
	chatSvc    service.ChatService
	llmFact    *llm.Factory

	mu   sync.Mutex
	bots map[string]context.CancelFunc // botToken → cancel
}

// NewManager creates a new bot Manager.
func NewManager(
	tenantRepo repository.TenantRepository,
	userSvc service.UserService,
	chatSvc service.ChatService,
	llmFact *llm.Factory,
) *Manager {
	return &Manager{
		tenantRepo: tenantRepo,
		userSvc:    userSvc,
		chatSvc:    chatSvc,
		llmFact:    llmFact,
		bots:       make(map[string]context.CancelFunc),
	}
}

// StartAll loads all active tenants and starts a bot goroutine for each.
func (m *Manager) StartAll(ctx context.Context) error {
	tenants, err := m.tenantRepo.ListActive(ctx)
	if err != nil {
		return fmt.Errorf("list active tenants: %w", err)
	}

	for i := range tenants {
		if err := m.startTenant(ctx, &tenants[i]); err != nil {
			slog.Error("failed to start bot for tenant", "tenant_id", tenants[i].ID, "err", err)
		}
	}
	return nil
}

// StopAll gracefully cancels all running bot goroutines.
func (m *Manager) StopAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for token, cancel := range m.bots {
		cancel()
		delete(m.bots, token)
	}
}

// startTenant starts a polling goroutine for the given tenant.
// It is a no-op if the tenant's bot is already running.
func (m *Manager) startTenant(ctx context.Context, tenant *domain.Tenant) error {
	if tenant.TelegramBotToken == "" {
		return nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, running := m.bots[tenant.TelegramBotToken]; running {
		return nil
	}

	botAPI, err := tgbotapi.NewBotAPI(tenant.TelegramBotToken)
	if err != nil {
		return fmt.Errorf("create bot API: %w", err)
	}

	tenantCopy := *tenant // capture
	botCtx, cancel := context.WithCancel(ctx)
	m.bots[tenant.TelegramBotToken] = cancel

	go func() {
		defer func() {
			m.mu.Lock()
			delete(m.bots, tenantCopy.TelegramBotToken)
			m.mu.Unlock()
		}()

		slog.Info("starting bot", "tenant", tenantCopy.Slug, "bot", botAPI.Self.UserName)
		m.runPolling(botCtx, botAPI, &tenantCopy)
		slog.Info("bot stopped", "tenant", tenantCopy.Slug)
	}()

	return nil
}

// runPolling runs the long-polling loop for a single tenant bot.
func (m *Manager) runPolling(ctx context.Context, bot *tgbotapi.BotAPI, tenant *domain.Tenant) {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	chatHandler := handlers.NewChatHandler(m.chatSvc, m.llmFact)
	feedbackHandler := handlers.NewFeedbackHandler()
	middleware := upsertUserMiddleware(m.userSvc)

	for {
		select {
		case <-ctx.Done():
			bot.StopReceivingUpdates()
			return

		case update, ok := <-updates:
			if !ok {
				return
			}
			m.handleUpdate(ctx, bot, update, tenant, chatHandler, feedbackHandler, middleware)
		}
	}
}

// handleUpdate dispatches a single Telegram update.
func (m *Manager) handleUpdate(
	ctx context.Context,
	bot *tgbotapi.BotAPI,
	update tgbotapi.Update,
	tenant *domain.Tenant,
	chatHandler *handlers.ChatHandler,
	feedbackHandler *handlers.FeedbackHandler,
	middleware middlewareFunc,
) {
	// Run middleware: resolve/create user and increment interaction counter.
	ctx, ok := middleware(ctx, bot, update, tenant)
	if !ok {
		return
	}

	user := UserFromContext(ctx)
	if user == nil {
		return
	}

	switch {
	// Handle /start command.
	case update.Message != nil && update.Message.IsCommand() && update.Message.Command() == "start":
		m.handleStart(bot, update.Message.Chat.ID, tenant, user)

	// Handle feedback callback buttons.
	case update.CallbackQuery != nil:
		feedbackHandler.HandleCallback(ctx, bot, update.CallbackQuery)

	// Handle regular text messages.
	case update.Message != nil && update.Message.Text != "":
		// Check if feedback should be requested before processing the chat message.
		if m.userSvc.ShouldRequestFeedback(user, tenant.Settings.FeedbackEveryN) {
			feedbackHandler.Ask(ctx, bot, update.Message.Chat.ID, user)
		}
		chatHandler.Handle(ctx, bot, update, tenant, user)
	}
}

// handleStart sends the welcome message for /start.
func (m *Manager) handleStart(bot *tgbotapi.BotAPI, chatID int64, tenant *domain.Tenant, user *domain.User) {
	name := user.FirstName
	if name == "" {
		name = "друг"
	}

	greeting := fmt.Sprintf("Привет, %s! 👋\n\nЯ — ваш персональный помощник в %s. Расскажите, что вас интересует, и я помогу подобрать лучшее.", name, tenant.Name)

	msg := tgbotapi.NewMessage(chatID, greeting)
	if _, err := bot.Send(msg); err != nil {
		slog.Warn("failed to send start message", "chat_id", chatID, "err", err)
	}
}
