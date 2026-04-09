package worker_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/llm"
	llmmocks "github.com/warenikov/chat_bot/internal/llm/mocks"
	repomocks "github.com/warenikov/chat_bot/internal/repository/mocks"
	"github.com/warenikov/chat_bot/internal/worker"
)

func TestTasteProfileWorker_SkipsUsersWithFewMessages(t *testing.T) {
	tenantRepo := &repomocks.TenantRepository{}
	userRepo := &repomocks.UserRepository{}
	dialogRepo := &repomocks.DialogRepository{}
	llmFact := llm.NewFactory()

	tenantID := uuid.New()
	tenant := domain.Tenant{
		ID:   tenantID,
		Slug: "beer-shop",
		LLMConfig: domain.LLMConfig{
			Provider: "mock",
			Model:    "test",
		},
	}

	mockProvider := &llmmocks.Provider{}
	llmFact.Register("mock", func(_ domain.LLMConfig) (llm.Provider, error) {
		return mockProvider, nil
	})

	tenantRepo.On("ListActive", mock.Anything).Return([]domain.Tenant{tenant}, nil)
	userRepo.On("List", mock.Anything, tenantID, 200, 0).Return([]domain.User{
		{ID: uuid.New(), TenantID: tenantID, InteractionCount: 3}, // below threshold
	}, 1, nil)

	w := worker.NewTasteProfileWorker(tenantRepo, userRepo, dialogRepo, llmFact, 10)
	w.Run(context.Background())

	// LLM must NOT be called for user with only 3 interactions.
	mockProvider.AssertNotCalled(t, "Chat")
}

func TestTasteProfileWorker_GeneratesProfileForEligibleUser(t *testing.T) {
	tenantRepo := &repomocks.TenantRepository{}
	userRepo := &repomocks.UserRepository{}
	dialogRepo := &repomocks.DialogRepository{}
	llmFact := llm.NewFactory()

	tenantID := uuid.New()
	userID := uuid.New()
	dialogID := uuid.New()

	tenant := domain.Tenant{
		ID:   tenantID,
		Slug: "beer-shop",
		LLMConfig: domain.LLMConfig{
			Provider: "mock",
			Model:    "test",
		},
	}
	user := domain.User{ID: userID, TenantID: tenantID, InteractionCount: 15}

	mockProvider := &llmmocks.Provider{}
	llmFact.Register("mock", func(_ domain.LLMConfig) (llm.Provider, error) {
		return mockProvider, nil
	})

	tenantRepo.On("ListActive", mock.Anything).Return([]domain.Tenant{tenant}, nil)
	userRepo.On("List", mock.Anything, tenantID, 200, 0).Return([]domain.User{user}, 1, nil)
	dialogRepo.On("GetOrCreateActive", mock.Anything, tenantID, userID).
		Return(&domain.Dialog{ID: dialogID, TenantID: tenantID, UserID: userID, IsActive: true}, nil)
	dialogRepo.On("GetHistory", mock.Anything, dialogID, 50).
		Return([]domain.Message{
			{ID: uuid.New(), Role: domain.RoleUser, Content: "Что посоветуешь из тёмного?"},
			{ID: uuid.New(), Role: domain.RoleAssistant, Content: "Рекомендую Guinness"},
		}, nil)
	mockProvider.On("Chat", mock.Anything, mock.AnythingOfType("llm.ChatRequest")).
		Return(llm.ChatResponse{Content: "Предпочитает тёмное пиво"}, nil)
	userRepo.On("UpdateTasteProfile", mock.Anything, userID, "Предпочитает тёмное пиво").Return(nil)

	w := worker.NewTasteProfileWorker(tenantRepo, userRepo, dialogRepo, llmFact, 10)
	w.Run(context.Background())

	mockProvider.AssertCalled(t, "Chat", mock.Anything, mock.AnythingOfType("llm.ChatRequest"))
	userRepo.AssertCalled(t, "UpdateTasteProfile", mock.Anything, userID, "Предпочитает тёмное пиво")
}
