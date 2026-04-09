package dto

// TenantResponse is the API representation of a tenant.
type TenantResponse struct {
	ID       string `json:"id"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

// UpdateTenantRequest is the payload for updating tenant basic info.
type UpdateTenantRequest struct {
	Name         string `json:"name"          validate:"required,min=2"`
	SystemPrompt string `json:"system_prompt"`
}

// LLMConfigRequest is the payload for updating tenant LLM config.
type LLMConfigRequest struct {
	Provider    string  `json:"provider"     validate:"required"`
	Model       string  `json:"model"        validate:"required"`
	APIKey      string  `json:"api_key"`
	BaseURL     string  `json:"base_url"`
	Temperature float64 `json:"temperature"`
	MaxTokens   int     `json:"max_tokens"`
}

// TenantSettingsRequest is the payload for updating tenant settings.
type TenantSettingsRequest struct {
	FeedbackEveryN     int `json:"feedback_every_n"     validate:"min=0"`
	MaxProductsContext int `json:"max_products_context" validate:"min=1"`
	MaxDialogHistory   int `json:"max_dialog_history"   validate:"min=1"`
}
