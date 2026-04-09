package handlers_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/mock"
	"github.com/warenikov/chat_bot/internal/bot/handlers"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/llm"
	llmmocks "github.com/warenikov/chat_bot/internal/llm/mocks"
	repomocks "github.com/warenikov/chat_bot/internal/repository/mocks"
	"github.com/warenikov/chat_bot/internal/service"
)

func TestChatHandler_ProcessMessage_WithProducts(t *testing.T) {
	dialogRepo := &repomocks.DialogRepository{}
	productRepo := &repomocks.ProductRepository{}
	chatSvc := service.NewChatService(dialogRepo, productRepo)

	tenantID := uuid.New()
	userID := uuid.New()
	dialogID := uuid.New()

	tenant := &domain.Tenant{
		ID:           tenantID,
		SystemPrompt: "Beer shop assistant",
		Settings:     domain.DefaultTenantSettings(),
		LLMConfig: domain.LLMConfig{
			Provider: "mock",
			Model:    "test-model",
		},
	}

	// Dialog repo expectations.
	dialogRepo.On("GetOrCreateActive", mock.Anything, tenantID, userID).
		Return(&domain.Dialog{ID: dialogID, TenantID: tenantID, UserID: userID, IsActive: true}, nil)
	dialogRepo.On("GetHistory", mock.Anything, dialogID, mock.AnythingOfType("int")).
		Return([]domain.Message{}, nil)
	dialogRepo.On("AddMessage", mock.Anything, mock.AnythingOfType("*domain.Message")).Return(nil).Times(2)

	// Product repo: one FTS result.
	productRepo.On("SearchFTS", mock.Anything, tenantID, "Есть ИПА?", mock.AnythingOfType("int")).
		Return([]domain.Product{{
			ID: uuid.New(), TenantID: tenantID, Name: "Хмель ИПА",
			Price: decimal.NewFromInt(250), Currency: "RUB",
		}}, nil)

	// LLM mock provider.
	mockProvider := &llmmocks.Provider{}
	mockProvider.On("Chat", mock.Anything, mock.AnythingOfType("llm.ChatRequest")).
		Return(llm.ChatResponse{Content: "Да, у нас есть ИПА!"}, nil)

	// LLM factory with mock provider.
	llmFact := llm.NewFactory()
	llmFact.Register("mock", func(_ domain.LLMConfig) (llm.Provider, error) {
		return mockProvider, nil
	})

	// Ensure ChatHandler can be constructed.
	h := handlers.NewChatHandler(chatSvc, llmFact)
	if h == nil {
		t.Fatal("expected non-nil chat handler")
	}

	// Test the underlying ChatService.ProcessMessage path end-to-end.
	provider, err := llmFact.Build(tenant.LLMConfig)
	if err != nil {
		t.Fatalf("build provider: %v", err)
	}

	resp, err := chatSvc.ProcessMessage(context.Background(), service.ChatMessageRequest{
		TenantID:    tenantID,
		UserID:      userID,
		Text:        "Есть ИПА?",
		Settings:    tenant.Settings,
		LLMProvider: provider,
	})
	if err != nil {
		t.Fatalf("process message: %v", err)
	}

	if resp.Text != "Да, у нас есть ИПА!" {
		t.Errorf("unexpected response: %q", resp.Text)
	}
	if len(resp.Products) != 1 {
		t.Errorf("expected 1 product, got %d", len(resp.Products))
	}
}
