package handlers_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/warenikov/chat_bot/internal/bot/handlers"
	"github.com/warenikov/chat_bot/internal/domain"
)

func TestFeedbackHandler_NotNil(t *testing.T) {
	h := handlers.NewFeedbackHandler()
	if h == nil {
		t.Fatal("expected non-nil handler")
	}
}

func TestChatHandler_Constructable(t *testing.T) {
	h := handlers.NewChatHandler(nil, nil)
	if h == nil {
		t.Fatal("expected non-nil chat handler")
	}

	_ = &domain.User{
		ID:        uuid.New(),
		FirstName: "Test.User",
	}
}
