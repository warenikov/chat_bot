package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/llm"
	"github.com/warenikov/chat_bot/internal/repository"
)

// ChatMessageRequest is the input for a single conversation turn.
type ChatMessageRequest struct {
	TenantID     uuid.UUID
	UserID       uuid.UUID
	Text         string
	SystemPrompt string        // tenant system prompt
	TasteProfile string        // user taste profile
	Settings     domain.TenantSettings
	LLMProvider  llm.Provider
}

// ChatMessageResponse is the output of a processed conversation turn.
type ChatMessageResponse struct {
	Text     string
	Products []domain.Product
}

// ChatService orchestrates the RAG pipeline for a single conversation turn.
type ChatService interface {
	ProcessMessage(ctx context.Context, req ChatMessageRequest) (ChatMessageResponse, error)
}

type chatService struct {
	dialogRepo  repository.DialogRepository
	productRepo repository.ProductRepository
}

// NewChatService creates a new ChatService.
func NewChatService(dialogRepo repository.DialogRepository, productRepo repository.ProductRepository) ChatService {
	return &chatService{dialogRepo: dialogRepo, productRepo: productRepo}
}

func (s *chatService) ProcessMessage(ctx context.Context, req ChatMessageRequest) (ChatMessageResponse, error) {
	// 1. Get or create active dialog.
	dialog, err := s.dialogRepo.GetOrCreateActive(ctx, req.TenantID, req.UserID)
	if err != nil {
		return ChatMessageResponse{}, fmt.Errorf("get dialog: %w", err)
	}

	// 2. Load recent history.
	history, err := s.dialogRepo.GetHistory(ctx, dialog.ID, req.Settings.MaxDialogHistory)
	if err != nil {
		return ChatMessageResponse{}, fmt.Errorf("get history: %w", err)
	}

	// 3. Pre-filter relevant products via FTS.
	products, err := s.productRepo.SearchFTS(ctx, req.TenantID, req.Text, req.Settings.MaxProductsContext)
	if err != nil {
		// Non-fatal: proceed without products context.
		products = nil
	}

	// 4. Build messages for LLM.
	messages := s.buildMessages(req, history, products)

	// 5. Call LLM.
	llmReq := llm.ChatRequest{
		Messages:    messages,
		Temperature: 0.7,
	}
	resp, err := req.LLMProvider.Chat(ctx, llmReq)
	if err != nil {
		return ChatMessageResponse{}, fmt.Errorf("llm chat: %w", err)
	}

	// 6. Persist user message and assistant reply.
	userMsg := &domain.Message{
		ID:       uuid.New(),
		DialogID: dialog.ID,
		TenantID: req.TenantID,
		Role:     domain.RoleUser,
		Content:  req.Text,
	}
	if err := s.dialogRepo.AddMessage(ctx, userMsg); err != nil {
		// Non-fatal: log in real app, don't break user experience.
		_ = err
	}

	assistantMsg := &domain.Message{
		ID:         uuid.New(),
		DialogID:   dialog.ID,
		TenantID:   req.TenantID,
		Role:       domain.RoleAssistant,
		Content:    resp.Content,
		TokenCount: resp.InputTokens + resp.OutputTokens,
	}
	if err := s.dialogRepo.AddMessage(ctx, assistantMsg); err != nil {
		_ = err
	}

	return ChatMessageResponse{
		Text:     resp.Content,
		Products: products,
	}, nil
}

// buildMessages assembles the full message list for the LLM call.
func (s *chatService) buildMessages(req ChatMessageRequest, history []domain.Message, products []domain.Product) []llm.Message {
	messages := make([]llm.Message, 0, len(history)+2)

	// System prompt = tenant prompt + user taste profile + products context.
	messages = append(messages, llm.Message{
		Role:    "system",
		Content: buildSystemPrompt(req.SystemPrompt, req.TasteProfile, products),
	})

	// Conversation history (oldest first).
	for _, m := range history {
		messages = append(messages, llm.Message{
			Role:    string(m.Role),
			Content: m.Content,
		})
	}

	// Current user message.
	messages = append(messages, llm.Message{
		Role:    "user",
		Content: req.Text,
	})

	return messages
}

// buildSystemPrompt combines tenant prompt, user taste profile and products into a system message.
func buildSystemPrompt(tenantPrompt, tasteProfile string, products []domain.Product) string {
	var sb strings.Builder

	sb.WriteString(tenantPrompt)

	if tasteProfile != "" {
		sb.WriteString("\n\n## Профиль покупателя\n")
		sb.WriteString(tasteProfile)
	}

	if len(products) > 0 {
		sb.WriteString("\n\n## Доступные товары\n")
		for _, p := range products {
			sb.WriteString(formatProductForLLM(p))
		}
	}

	return sb.String()
}

// formatProductForLLM serialises a product in a compact format to save tokens.
func formatProductForLLM(p domain.Product) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("ID: %s\n", p.ID))
	sb.WriteString(fmt.Sprintf("Название: %s\n", p.Name))
	if !p.Price.IsZero() {
		sb.WriteString(fmt.Sprintf("Цена: %s %s\n", p.Price.String(), p.Currency))
	}
	if p.Description != "" {
		// Truncate long descriptions to keep token count manageable.
		desc := p.Description
		if len(desc) > 200 {
			desc = desc[:200] + "..."
		}
		sb.WriteString(fmt.Sprintf("Описание: %s\n", desc))
	}
	if p.Composition != "" {
		sb.WriteString(fmt.Sprintf("Состав: %s\n", p.Composition))
	}
	sb.WriteString("---\n")
	return sb.String()
}
