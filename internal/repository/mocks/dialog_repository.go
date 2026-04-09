package mocks

import (
	"context"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/warenikov/chat_bot/internal/domain"
)

// DialogRepository is a mock implementation of repository.DialogRepository.
type DialogRepository struct {
	mock.Mock
}

func (m *DialogRepository) GetOrCreateActive(ctx context.Context, tenantID, userID uuid.UUID) (*domain.Dialog, error) {
	args := m.Called(ctx, tenantID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Dialog), args.Error(1)
}

func (m *DialogRepository) GetHistory(ctx context.Context, dialogID uuid.UUID, limit int) ([]domain.Message, error) {
	args := m.Called(ctx, dialogID, limit)
	return args.Get(0).([]domain.Message), args.Error(1)
}

func (m *DialogRepository) AddMessage(ctx context.Context, msg *domain.Message) error {
	args := m.Called(ctx, msg)
	return args.Error(0)
}

func (m *DialogRepository) CloseDialog(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
