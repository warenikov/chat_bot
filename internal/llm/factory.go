package llm

import (
	"fmt"
	"sync"

	"github.com/warenikov/chat_bot/internal/domain"
)

// ProviderBuilder is a constructor function for a Provider.
type ProviderBuilder func(cfg domain.LLMConfig) (Provider, error)

// Factory creates and caches LLM providers per tenant configuration.
type Factory struct {
	mu       sync.RWMutex
	builders map[string]ProviderBuilder
	cache    map[string]Provider // key: provider+model+baseURL
}

// NewFactory creates a Factory with no registered builders.
func NewFactory() *Factory {
	return &Factory{
		builders: make(map[string]ProviderBuilder),
		cache:    make(map[string]Provider),
	}
}

// Register adds a builder for the given provider name.
func (f *Factory) Register(name string, builder ProviderBuilder) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.builders[name] = builder
}

// Build returns a Provider for the given tenant LLM configuration.
// Providers are cached by (provider, model, base_url) key.
func (f *Factory) Build(cfg domain.LLMConfig) (Provider, error) {
	key := fmt.Sprintf("%s|%s|%s", cfg.Provider, cfg.Model, cfg.BaseURL)

	f.mu.RLock()
	if p, ok := f.cache[key]; ok {
		f.mu.RUnlock()
		return p, nil
	}
	f.mu.RUnlock()

	f.mu.Lock()
	defer f.mu.Unlock()

	// Double-check after acquiring write lock.
	if p, ok := f.cache[key]; ok {
		return p, nil
	}

	builder, ok := f.builders[cfg.Provider]
	if !ok {
		return nil, fmt.Errorf("unknown LLM provider %q", cfg.Provider)
	}

	p, err := builder(cfg)
	if err != nil {
		return nil, fmt.Errorf("build provider %q: %w", cfg.Provider, err)
	}

	f.cache[key] = p
	return p, nil
}
