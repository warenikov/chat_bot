// Package worker contains background jobs.
package worker

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/llm"
	"github.com/warenikov/chat_bot/internal/repository"
)

const tasteProfileHistoryLimit = 50

// TasteProfileWorker generates per-user taste profiles using an LLM.
type TasteProfileWorker struct {
	tenantRepo repository.TenantRepository
	userRepo   repository.UserRepository
	dialogRepo repository.DialogRepository
	llmFact    *llm.Factory
	minMsgs    int // minimum message count before generating a profile
}

// NewTasteProfileWorker creates a new TasteProfileWorker.
// minMessages is the minimum interaction count required before generating a profile.
func NewTasteProfileWorker(
	tenantRepo repository.TenantRepository,
	userRepo repository.UserRepository,
	dialogRepo repository.DialogRepository,
	llmFact *llm.Factory,
	minMessages int,
) *TasteProfileWorker {
	if minMessages <= 0 {
		minMessages = 10
	}
	return &TasteProfileWorker{
		tenantRepo: tenantRepo,
		userRepo:   userRepo,
		dialogRepo: dialogRepo,
		llmFact:    llmFact,
		minMsgs:    minMessages,
	}
}

// Run iterates over all active tenants and generates taste profiles for eligible users.
func (w *TasteProfileWorker) Run(ctx context.Context) {
	tenants, err := w.tenantRepo.ListActive(ctx)
	if err != nil {
		slog.Error("taste_profile: list tenants", "err", err)
		return
	}

	for _, t := range tenants {
		w.processTenant(ctx, t)
	}
}

func (w *TasteProfileWorker) processTenant(ctx context.Context, t domain.Tenant) {
	provider, err := w.llmFact.Build(t.LLMConfig)
	if err != nil {
		slog.Warn("taste_profile: build provider", "tenant", t.Slug, "err", err)
		return
	}

	users, _, err := w.userRepo.List(ctx, t.ID, 200, 0)
	if err != nil {
		slog.Error("taste_profile: list users", "tenant", t.Slug, "err", err)
		return
	}

	for _, u := range users {
		if u.InteractionCount < w.minMsgs {
			continue
		}
		if err := w.generateProfile(ctx, t, u, provider); err != nil {
			slog.Warn("taste_profile: generate", "user_id", u.ID, "err", err)
		}
	}
}

func (w *TasteProfileWorker) generateProfile(ctx context.Context, t domain.Tenant, u domain.User, provider llm.Provider) error {
	dialog, err := w.dialogRepo.GetOrCreateActive(ctx, t.ID, u.ID)
	if err != nil {
		return fmt.Errorf("get dialog: %w", err)
	}

	history, err := w.dialogRepo.GetHistory(ctx, dialog.ID, tasteProfileHistoryLimit)
	if err != nil {
		return fmt.Errorf("get history: %w", err)
	}

	if len(history) == 0 {
		return nil
	}

	// Build a summary prompt.
	var sb strings.Builder
	sb.WriteString("На основе следующего диалога с покупателем составь краткий профиль его вкусовых предпочтений (2-4 предложения). ")
	sb.WriteString("Профиль будет использоваться для персонализации рекомендаций.\n\nДиалог:\n")
	for _, m := range history {
		if m.Role == domain.RoleUser {
			sb.WriteString("Покупатель: " + m.Content + "\n")
		} else if m.Role == domain.RoleAssistant {
			sb.WriteString("Ассистент: " + m.Content + "\n")
		}
	}

	resp, err := provider.Chat(ctx, llm.ChatRequest{
		Messages: []llm.Message{
			{Role: "system", Content: "Ты анализируешь диалоги и составляешь профили предпочтений покупателей."},
			{Role: "user", Content: sb.String()},
		},
		Temperature: 0.3,
	})
	if err != nil {
		return fmt.Errorf("llm chat: %w", err)
	}

	if err := w.userRepo.UpdateTasteProfile(ctx, u.ID, resp.Content); err != nil {
		return fmt.Errorf("update taste profile: %w", err)
	}

	slog.Info("taste_profile: updated", "user_id", u.ID, "tenant", t.Slug)
	return nil
}
