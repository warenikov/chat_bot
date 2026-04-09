package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/stretchr/testify/mock"
	llmtypes "github.com/warenikov/chat_bot/internal/llm"
	llmprovmocks "github.com/warenikov/chat_bot/internal/llm/mocks"
	repomocks "github.com/warenikov/chat_bot/internal/repository/mocks"
	"github.com/warenikov/chat_bot/internal/service"
)

func defaultSettings() domain.TenantSettings {
	return domain.TenantSettings{
		MaxDialogHistory:   10,
		MaxProductsContext: 5,
		FeedbackEveryN:     10,
	}
}

func TestChatService_ProcessMessage_Success(t *testing.T) {
	dialogRepo := &repomocks.DialogRepository{}
	productRepo := &repomocks.ProductRepository{}
	llmProvider := &llmprovmocks.Provider{}
	ctx := context.Background()

	tenantID := uuid.New()
	userID := uuid.New()
	dialogID := uuid.New()

	dialog := &domain.Dialog{ID: dialogID, TenantID: tenantID, UserID: userID}
	history := []domain.Message{
		{ID: uuid.New(), Role: domain.RoleUser, Content: "привет"},
	}
	products := []domain.Product{
		{ID: uuid.New(), Name: "IPA Beer", Price: decimal.NewFromInt(150)},
	}

	dialogRepo.On("GetOrCreateActive", ctx, tenantID, userID).Return(dialog, nil)
	dialogRepo.On("GetHistory", ctx, dialogID, 10).Return(history, nil)
	productRepo.On("SearchFTS", ctx, tenantID, "есть ипа?", 5).Return(products, nil)
	llmProvider.On("Chat", ctx, mockAnything).Return(llmtypes.ChatResponse{Content: "Да, есть IPA!"}, nil)
	dialogRepo.On("AddMessage", ctx, mockAnything).Return(nil).Times(2)

	svc := service.NewChatService(dialogRepo, productRepo)
	resp, err := svc.ProcessMessage(ctx, service.ChatMessageRequest{
		TenantID:     tenantID,
		UserID:       userID,
		Text:         "есть ипа?",
		SystemPrompt: "Ты помощник пивного магазина.",
		Settings:     defaultSettings(),
		LLMProvider:  llmProvider,
	})

	require.NoError(t, err)
	assert.Equal(t, "Да, есть IPA!", resp.Text)
	assert.Len(t, resp.Products, 1)
	dialogRepo.AssertExpectations(t)
	productRepo.AssertExpectations(t)
	llmProvider.AssertExpectations(t)
}

func TestChatService_ProcessMessage_SearchFailureNonFatal(t *testing.T) {
	dialogRepo := &repomocks.DialogRepository{}
	productRepo := &repomocks.ProductRepository{}
	llmProvider := &llmprovmocks.Provider{}
	ctx := context.Background()

	tenantID := uuid.New()
	userID := uuid.New()
	dialogID := uuid.New()

	dialogRepo.On("GetOrCreateActive", ctx, tenantID, userID).Return(&domain.Dialog{ID: dialogID}, nil)
	dialogRepo.On("GetHistory", ctx, dialogID, 10).Return([]domain.Message{}, nil)
	// FTS search fails — should not break the flow.
	productRepo.On("SearchFTS", ctx, tenantID, "пиво", 5).Return([]domain.Product(nil), assert.AnError)
	llmProvider.On("Chat", ctx, mockAnything).Return(llmtypes.ChatResponse{Content: "Расскажите подробнее."}, nil)
	dialogRepo.On("AddMessage", ctx, mockAnything).Return(nil).Times(2)

	svc := service.NewChatService(dialogRepo, productRepo)
	resp, err := svc.ProcessMessage(ctx, service.ChatMessageRequest{
		TenantID:    tenantID,
		UserID:      userID,
		Text:        "пиво",
		Settings:    defaultSettings(),
		LLMProvider: llmProvider,
	})

	require.NoError(t, err)
	assert.Equal(t, "Расскажите подробнее.", resp.Text)
	assert.Empty(t, resp.Products)
}

func TestChatService_ProcessMessage_DialogError(t *testing.T) {
	dialogRepo := &repomocks.DialogRepository{}
	productRepo := &repomocks.ProductRepository{}
	llmProvider := &llmprovmocks.Provider{}
	ctx := context.Background()

	tenantID := uuid.New()
	userID := uuid.New()

	dialogRepo.On("GetOrCreateActive", ctx, tenantID, userID).Return(nil, assert.AnError)

	svc := service.NewChatService(dialogRepo, productRepo)
	_, err := svc.ProcessMessage(ctx, service.ChatMessageRequest{
		TenantID:    tenantID,
		UserID:      userID,
		Text:        "привет",
		Settings:    defaultSettings(),
		LLMProvider: llmProvider,
	})

	assert.Error(t, err)
}

func TestChatService_ProcessMessage_WithTasteProfile(t *testing.T) {
	dialogRepo := &repomocks.DialogRepository{}
	productRepo := &repomocks.ProductRepository{}
	llmProvider := &llmprovmocks.Provider{}
	ctx := context.Background()

	tenantID := uuid.New()
	userID := uuid.New()
	dialogID := uuid.New()

	dialogRepo.On("GetOrCreateActive", ctx, tenantID, userID).Return(&domain.Dialog{ID: dialogID}, nil)
	dialogRepo.On("GetHistory", ctx, dialogID, 10).Return([]domain.Message{}, nil)
	productRepo.On("SearchFTS", ctx, tenantID, "что посоветуешь?", 5).Return([]domain.Product{}, nil)

	// Capture the actual LLM request to verify taste profile is injected.
	var capturedReq llmtypes.ChatRequest
	llmProvider.On("Chat", ctx, mockAnything).Run(func(args mock.Arguments) {
		capturedReq = args.Get(1).(llmtypes.ChatRequest)
	}).Return(llmtypes.ChatResponse{Content: "Попробуйте IPA!"}, nil)
	dialogRepo.On("AddMessage", ctx, mockAnything).Return(nil).Times(2)

	svc := service.NewChatService(dialogRepo, productRepo)
	_, err := svc.ProcessMessage(ctx, service.ChatMessageRequest{
		TenantID:     tenantID,
		UserID:       userID,
		Text:         "что посоветуешь?",
		SystemPrompt: "Ты помощник.",
		TasteProfile: "Любит тёмное пиво с горьким вкусом.",
		Settings:     defaultSettings(),
		LLMProvider:  llmProvider,
	})

	require.NoError(t, err)
	systemMsg := capturedReq.Messages[0]
	assert.Equal(t, "system", systemMsg.Role)
	assert.Contains(t, systemMsg.Content, "Любит тёмное пиво с горьким вкусом.")
}
