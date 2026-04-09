package mocks

import (
	"context"

	"github.com/stretchr/testify/mock"
	"github.com/warenikov/chat_bot/internal/llm"
)

// Provider is a mock implementation of llm.Provider.
type Provider struct {
	mock.Mock
}

func (m *Provider) Chat(ctx context.Context, req llm.ChatRequest) (llm.ChatResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(llm.ChatResponse), args.Error(1)
}

func (m *Provider) ChatStream(ctx context.Context, req llm.ChatRequest) (<-chan llm.StreamChunk, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(<-chan llm.StreamChunk), args.Error(1)
}

func (m *Provider) Name() string {
	args := m.Called()
	return args.String(0)
}
