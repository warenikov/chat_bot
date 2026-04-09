package mocks

import (
	"context"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/warenikov/chat_bot/internal/domain"
)

// StaffRepository is a mock implementation of repository.StaffRepository.
type StaffRepository struct {
	mock.Mock
}

func (m *StaffRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.StaffUser, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.StaffUser), args.Error(1)
}

func (m *StaffRepository) GetByEmail(ctx context.Context, email string) (*domain.StaffUser, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.StaffUser), args.Error(1)
}

func (m *StaffRepository) GetByTelegramID(ctx context.Context, telegramID int64) (*domain.StaffUser, error) {
	args := m.Called(ctx, telegramID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.StaffUser), args.Error(1)
}

func (m *StaffRepository) ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]domain.StaffUser, error) {
	args := m.Called(ctx, tenantID)
	return args.Get(0).([]domain.StaffUser), args.Error(1)
}

func (m *StaffRepository) Create(ctx context.Context, s *domain.StaffUser) error {
	args := m.Called(ctx, s)
	return args.Error(0)
}

func (m *StaffRepository) Update(ctx context.Context, s *domain.StaffUser) error {
	args := m.Called(ctx, s)
	return args.Error(0)
}

func (m *StaffRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
