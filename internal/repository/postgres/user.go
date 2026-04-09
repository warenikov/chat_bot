package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository"
)

type userRepo struct {
	pool *pgxpool.Pool
}

// NewUserRepository creates a PostgreSQL-backed UserRepository.
func NewUserRepository(pool *pgxpool.Pool) repository.UserRepository {
	return &userRepo{pool: pool}
}

const userSelect = `
	SELECT id, tenant_id, telegram_id, username, first_name, last_name,
	       taste_profile, interaction_count, last_feedback_at, metadata,
	       created_at, updated_at
	FROM users`

func (r *userRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	row := r.pool.QueryRow(ctx, userSelect+` WHERE id=$1`, id)
	return scanUser(row)
}

func (r *userRepo) GetByTelegramID(ctx context.Context, tenantID uuid.UUID, telegramID int64) (*domain.User, error) {
	row := r.pool.QueryRow(ctx, userSelect+` WHERE tenant_id=$1 AND telegram_id=$2`, tenantID, telegramID)
	return scanUser(row)
}

func (r *userRepo) List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]domain.User, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM users WHERE tenant_id=$1`, tenantID,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}

	rows, err := r.pool.Query(ctx,
		userSelect+` WHERE tenant_id=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		tenantID, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, *u)
	}
	return users, total, rows.Err()
}

func (r *userRepo) Upsert(ctx context.Context, u *domain.User) error {
	metaJSON, err := json.Marshal(u.Metadata)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO users (id, tenant_id, telegram_id, username, first_name, last_name,
		                   taste_profile, interaction_count, metadata)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (tenant_id, telegram_id) DO UPDATE SET
			username=EXCLUDED.username,
			first_name=EXCLUDED.first_name,
			last_name=EXCLUDED.last_name,
			updated_at=NOW()`,
		u.ID, u.TenantID, u.TelegramID, u.Username, u.FirstName, u.LastName,
		u.TasteProfile, u.InteractionCount, metaJSON,
	)
	if err != nil {
		return fmt.Errorf("upsert user: %w", err)
	}
	return nil
}

func (r *userRepo) UpdateTasteProfile(ctx context.Context, id uuid.UUID, profile string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET taste_profile=$1, updated_at=NOW() WHERE id=$2`,
		profile, id,
	)
	if err != nil {
		return fmt.Errorf("update taste profile: %w", err)
	}
	return nil
}

func (r *userRepo) IncrementInteractionCount(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET interaction_count=interaction_count+1, updated_at=NOW() WHERE id=$1`,
		id,
	)
	if err != nil {
		return fmt.Errorf("increment interaction count: %w", err)
	}
	return nil
}

type userScanner interface {
	Scan(dest ...any) error
}

func scanUser(s userScanner) (*domain.User, error) {
	var u domain.User
	var metaJSON []byte

	err := s.Scan(
		&u.ID, &u.TenantID, &u.TelegramID, &u.Username, &u.FirstName, &u.LastName,
		&u.TasteProfile, &u.InteractionCount, &u.LastFeedbackAt, &metaJSON,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("scan user: %w", err)
	}

	if len(metaJSON) > 0 {
		if err := json.Unmarshal(metaJSON, &u.Metadata); err != nil {
			return nil, fmt.Errorf("unmarshal metadata: %w", err)
		}
	}

	return &u, nil
}
