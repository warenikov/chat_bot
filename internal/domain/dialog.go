package domain

import (
	"time"

	"github.com/google/uuid"
)

// MessageRole defines who authored a message in a dialog.
type MessageRole string

const (
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
	RoleSystem    MessageRole = "system"
)

// Dialog represents an active conversation session between a user and the AI.
type Dialog struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	UserID    uuid.UUID
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Message is a single turn within a dialog.
type Message struct {
	ID         uuid.UUID
	DialogID   uuid.UUID
	TenantID   uuid.UUID
	Role       MessageRole
	Content    string
	TokenCount int
	Metadata   map[string]any
	CreatedAt  time.Time
}
