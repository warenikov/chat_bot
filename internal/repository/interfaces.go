package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/warenikov/chat_bot/internal/domain"
)

// TenantRepository handles persistence for tenants.
type TenantRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Tenant, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Tenant, error)
	GetByBotToken(ctx context.Context, token string) (*domain.Tenant, error)
	ListActive(ctx context.Context) ([]domain.Tenant, error)
	Create(ctx context.Context, t *domain.Tenant) error
	Update(ctx context.Context, t *domain.Tenant) error
}

// ProductRepository handles persistence and search for products.
type ProductRepository interface {
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Product, error)
	Create(ctx context.Context, p *domain.Product) error
	Update(ctx context.Context, p *domain.Product) error
	Delete(ctx context.Context, tenantID, id uuid.UUID) error
	List(ctx context.Context, tenantID uuid.UUID, filter domain.ProductFilter) (domain.SearchResult, error)
	BulkUpsert(ctx context.Context, tenantID uuid.UUID, products []domain.Product) error
	SearchFTS(ctx context.Context, tenantID uuid.UUID, query string, limit int) ([]domain.Product, error)
}

// StaffRepository handles persistence for staff users (owner/manager/superadmin).
type StaffRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*domain.StaffUser, error)
	GetByEmail(ctx context.Context, email string) (*domain.StaffUser, error)
	GetByTelegramID(ctx context.Context, telegramID int64) (*domain.StaffUser, error)
	ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]domain.StaffUser, error)
	Create(ctx context.Context, s *domain.StaffUser) error
	Update(ctx context.Context, s *domain.StaffUser) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// UserRepository handles persistence for end-customers.
type UserRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetByTelegramID(ctx context.Context, tenantID uuid.UUID, telegramID int64) (*domain.User, error)
	List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]domain.User, int, error)
	Upsert(ctx context.Context, u *domain.User) error
	UpdateTasteProfile(ctx context.Context, id uuid.UUID, profile string) error
	IncrementInteractionCount(ctx context.Context, id uuid.UUID) error
}

// DialogRepository handles conversation sessions and messages.
type DialogRepository interface {
	GetOrCreateActive(ctx context.Context, tenantID, userID uuid.UUID) (*domain.Dialog, error)
	GetHistory(ctx context.Context, dialogID uuid.UUID, limit int) ([]domain.Message, error)
	AddMessage(ctx context.Context, msg *domain.Message) error
	CloseDialog(ctx context.Context, id uuid.UUID) error
}

// OrderRepository handles order persistence.
type OrderRepository interface {
	GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Order, error)
	List(ctx context.Context, tenantID uuid.UUID, status domain.OrderStatus, limit, offset int) ([]domain.Order, int, error)
	Create(ctx context.Context, o *domain.Order) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.OrderStatus) error
}
