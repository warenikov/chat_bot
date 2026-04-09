package llm_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/llm"
	llmmocks "github.com/warenikov/chat_bot/internal/llm/mocks"
)

func TestFactory_Build_UnknownProvider(t *testing.T) {
	f := llm.NewFactory()
	_, err := f.Build(domain.LLMConfig{Provider: "unknown"})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown LLM provider")
}

func TestFactory_Build_RegisteredProvider(t *testing.T) {
	f := llm.NewFactory()

	mockProvider := &llmmocks.Provider{}
	mockProvider.On("Name").Return("test-provider")

	f.Register("test-provider", func(cfg domain.LLMConfig) (llm.Provider, error) {
		return mockProvider, nil
	})

	p, err := f.Build(domain.LLMConfig{Provider: "test-provider", Model: "test-model"})
	require.NoError(t, err)
	assert.Equal(t, "test-provider", p.Name())
}

func TestFactory_Build_CachesProvider(t *testing.T) {
	f := llm.NewFactory()
	callCount := 0

	f.Register("cached", func(cfg domain.LLMConfig) (llm.Provider, error) {
		callCount++
		mock := &llmmocks.Provider{}
		mock.On("Name").Return("cached")
		return mock, nil
	})

	cfg := domain.LLMConfig{Provider: "cached", Model: "m1", BaseURL: ""}

	p1, err := f.Build(cfg)
	require.NoError(t, err)

	p2, err := f.Build(cfg)
	require.NoError(t, err)

	assert.Same(t, p1, p2, "factory should return the same cached instance")
	assert.Equal(t, 1, callCount, "builder should be called only once")
}

func TestFactory_Build_DifferentConfigsMakesDifferentProviders(t *testing.T) {
	f := llm.NewFactory()

	f.Register("multi", func(cfg domain.LLMConfig) (llm.Provider, error) {
		m := &llmmocks.Provider{}
		m.On("Name").Return("multi")
		return m, nil
	})

	p1, _ := f.Build(domain.LLMConfig{Provider: "multi", Model: "model-a"})
	p2, _ := f.Build(domain.LLMConfig{Provider: "multi", Model: "model-b"})

	assert.NotSame(t, p1, p2)
}
