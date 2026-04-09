package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository"
)

// UserService manages end-customers (Telegram users).
type UserService interface {
	// GetOrCreate returns an existing user or creates one on first contact.
	GetOrCreate(ctx context.Context, tenantID uuid.UUID, telegramID int64, username, firstName, lastName string) (*domain.User, error)
	// IncrementInteraction increments the interaction counter.
	IncrementInteraction(ctx context.Context, userID uuid.UUID) error
	// ShouldRequestFeedback returns true when it is time to ask for feedback.
	ShouldRequestFeedback(user *domain.User, feedbackEveryN int) bool
	// UpdateTasteProfile stores the AI-generated preference summary.
	UpdateTasteProfile(ctx context.Context, userID uuid.UUID, profile string) error
	// List returns paginated users for a tenant.
	List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]domain.User, int, error)
}

type userService struct {
	repo repository.UserRepository
}

// NewUserService creates a new UserService.
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) GetOrCreate(ctx context.Context, tenantID uuid.UUID, telegramID int64, username, firstName, lastName string) (*domain.User, error) {
	u, err := s.repo.GetByTelegramID(ctx, tenantID, telegramID)
	if err == nil {
		return u, nil
	}
	if err != domain.ErrNotFound {
		return nil, fmt.Errorf("get user by telegram id: %w", err)
	}

	u = &domain.User{
		ID:         uuid.New(),
		TenantID:   tenantID,
		TelegramID: telegramID,
		Username:   username,
		FirstName:  firstName,
		LastName:   lastName,
	}
	if err := s.repo.Upsert(ctx, u); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}

func (s *userService) IncrementInteraction(ctx context.Context, userID uuid.UUID) error {
	if err := s.repo.IncrementInteractionCount(ctx, userID); err != nil {
		return fmt.Errorf("increment interaction: %w", err)
	}
	return nil
}

func (s *userService) ShouldRequestFeedback(user *domain.User, feedbackEveryN int) bool {
	if feedbackEveryN <= 0 || user.InteractionCount == 0 {
		return false
	}
	return user.InteractionCount%feedbackEveryN == 0
}

func (s *userService) UpdateTasteProfile(ctx context.Context, userID uuid.UUID, profile string) error {
	if err := s.repo.UpdateTasteProfile(ctx, userID, profile); err != nil {
		return fmt.Errorf("update taste profile: %w", err)
	}
	return nil
}

func (s *userService) List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]domain.User, int, error) {
	if limit <= 0 {
		limit = 20
	}
	users, total, err := s.repo.List(ctx, tenantID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	return users, total, nil
}
