package domain

import (
	"time"

	"github.com/google/uuid"
)

// Tenant represents a business that uses the ShopAI platform.
type Tenant struct {
	ID               uuid.UUID
	Slug             string
	Name             string
	TelegramBotToken string
	SystemPrompt     string
	LLMConfig        LLMConfig
	Settings         TenantSettings
	IsActive         bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// LLMConfig holds per-tenant LLM provider configuration.
type LLMConfig struct {
	Provider       string  `json:"provider"`        // "deepseek", "openai", "anthropic", "ollama"
	Model          string  `json:"model"`
	APIKeyEncrypted string  `json:"api_key_enc"`     // AES-GCM encrypted
	BaseURL        string  `json:"base_url"`        // custom endpoint (Ollama, etc.)
	Temperature    float64 `json:"temperature"`
	MaxTokens      int     `json:"max_tokens"`
}

// TenantSettings holds configurable behaviour settings per tenant.
type TenantSettings struct {
	FeedbackEveryN     int `json:"feedback_every_n"`      // send feedback request every N interactions
	MaxProductsContext int `json:"max_products_context"`  // products injected into LLM context
	MaxDialogHistory   int `json:"max_dialog_history"`    // messages kept in context window
}

// DefaultTenantSettings returns sensible defaults for a new tenant.
func DefaultTenantSettings() TenantSettings {
	return TenantSettings{
		FeedbackEveryN:     10,
		MaxProductsContext: 15,
		MaxDialogHistory:   20,
	}
}
