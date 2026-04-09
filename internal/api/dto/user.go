package dto

import "time"

// UserResponse is the API representation of a buyer.
type UserResponse struct {
	ID               string     `json:"id"`
	TelegramID       int64      `json:"telegram_id"`
	Username         string     `json:"username,omitempty"`
	FirstName        string     `json:"first_name,omitempty"`
	LastName         string     `json:"last_name,omitempty"`
	TasteProfile     string     `json:"taste_profile,omitempty"`
	InteractionCount int        `json:"interaction_count"`
	LastFeedbackAt   *time.Time `json:"last_feedback_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}
