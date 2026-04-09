package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository"
)

type staffRepo struct {
	pool *pgxpool.Pool
}

// NewStaffRepository creates a PostgreSQL-backed StaffRepository.
func NewStaffRepository(pool *pgxpool.Pool) repository.StaffRepository {
	return &staffRepo{pool: pool}
}

const staffSelect = `
	SELECT id, tenant_id, email, password_hash, telegram_id,
	       role, is_active, email_verified_at, created_at, updated_at
	FROM staff_users`

func (r *staffRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.StaffUser, error) {
	row := r.pool.QueryRow(ctx, staffSelect+` WHERE id=$1`, id)
	return scanStaff(row)
}

func (r *staffRepo) GetByEmail(ctx context.Context, email string) (*domain.StaffUser, error) {
	row := r.pool.QueryRow(ctx, staffSelect+` WHERE email=$1`, email)
	return scanStaff(row)
}

func (r *staffRepo) GetByTelegramID(ctx context.Context, telegramID int64) (*domain.StaffUser, error) {
	row := r.pool.QueryRow(ctx, staffSelect+` WHERE telegram_id=$1`, telegramID)
	return scanStaff(row)
}

func (r *staffRepo) ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]domain.StaffUser, error) {
	rows, err := r.pool.Query(ctx, staffSelect+` WHERE tenant_id=$1 ORDER BY created_at`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list staff by tenant: %w", err)
	}
	defer rows.Close()

	var result []domain.StaffUser
	for rows.Next() {
		s, err := scanStaff(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *s)
	}
	return result, rows.Err()
}

func (r *staffRepo) Create(ctx context.Context, s *domain.StaffUser) error {
	var tenantID *uuid.UUID
	if s.TenantID != uuid.Nil {
		tenantID = &s.TenantID
	}

	_, err := r.pool.Exec(ctx, `
		INSERT INTO staff_users (id, tenant_id, email, password_hash, telegram_id,
		                         role, is_active, email_verified_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		s.ID, tenantID, s.Email, s.PasswordHash, s.TelegramID,
		s.Role, s.IsActive, s.EmailVerifiedAt,
	)
	if err != nil {
		return fmt.Errorf("create staff user: %w", err)
	}
	return nil
}

func (r *staffRepo) Update(ctx context.Context, s *domain.StaffUser) error {
	var tenantID *uuid.UUID
	if s.TenantID != uuid.Nil {
		tenantID = &s.TenantID
	}

	_, err := r.pool.Exec(ctx, `
		UPDATE staff_users
		SET tenant_id=$1, email=$2, password_hash=$3, telegram_id=$4,
		    role=$5, is_active=$6, email_verified_at=$7, updated_at=NOW()
		WHERE id=$8`,
		tenantID, s.Email, s.PasswordHash, s.TelegramID,
		s.Role, s.IsActive, s.EmailVerifiedAt, s.ID,
	)
	if err != nil {
		return fmt.Errorf("update staff user: %w", err)
	}
	return nil
}

func (r *staffRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM staff_users WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("delete staff user: %w", err)
	}
	return nil
}

type staffScanner interface {
	Scan(dest ...any) error
}

func scanStaff(s staffScanner) (*domain.StaffUser, error) {
	var u domain.StaffUser
	var tenantID *uuid.UUID

	err := s.Scan(
		&u.ID, &tenantID, &u.Email, &u.PasswordHash, &u.TelegramID,
		&u.Role, &u.IsActive, &u.EmailVerifiedAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("scan staff user: %w", err)
	}

	if tenantID != nil {
		u.TenantID = *tenantID
	}

	return &u, nil
}
