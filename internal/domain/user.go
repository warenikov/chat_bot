package domain

import (
	"time"

	"github.com/google/uuid"
)

// User represents an end-customer interacting via Telegram.
type User struct {
	ID               uuid.UUID
	TenantID         uuid.UUID
	TelegramID       int64
	Username         string
	FirstName        string
	LastName         string
	TasteProfile     string // AI-generated preference summary
	InteractionCount int
	LastFeedbackAt   *time.Time
	Metadata         map[string]any
	CreatedAt        time.Time
	UpdatedAt        time.Time
}
