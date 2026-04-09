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

type tenantRepo struct {
	pool *pgxpool.Pool
}

// NewTenantRepository creates a PostgreSQL-backed TenantRepository.
func NewTenantRepository(pool *pgxpool.Pool) repository.TenantRepository {
	return &tenantRepo{pool: pool}
}

func (r *tenantRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Tenant, error) {
	return r.getBy(ctx, "id", id)
}

func (r *tenantRepo) GetBySlug(ctx context.Context, slug string) (*domain.Tenant, error) {
	return r.getBy(ctx, "slug", slug)
}

func (r *tenantRepo) GetByBotToken(ctx context.Context, token string) (*domain.Tenant, error) {
	return r.getBy(ctx, "telegram_bot_token", token)
}

func (r *tenantRepo) getBy(ctx context.Context, col string, val any) (*domain.Tenant, error) {
	q := fmt.Sprintf(`
		SELECT id, slug, name, telegram_bot_token, system_prompt,
		       llm_config, settings, is_active, created_at, updated_at
		FROM tenants WHERE %s = $1`, col)

	row := r.pool.QueryRow(ctx, q, val)
	return scanTenant(row)
}

func (r *tenantRepo) ListActive(ctx context.Context) ([]domain.Tenant, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, slug, name, telegram_bot_token, system_prompt,
		       llm_config, settings, is_active, created_at, updated_at
		FROM tenants WHERE is_active = true ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("list active tenants: %w", err)
	}
	defer rows.Close()

	var tenants []domain.Tenant
	for rows.Next() {
		t, err := scanTenant(rows)
		if err != nil {
			return nil, err
		}
		tenants = append(tenants, *t)
	}
	return tenants, rows.Err()
}

func (r *tenantRepo) Create(ctx context.Context, t *domain.Tenant) error {
	llmJSON, err := json.Marshal(t.LLMConfig)
	if err != nil {
		return fmt.Errorf("marshal llm_config: %w", err)
	}
	settingsJSON, err := json.Marshal(t.Settings)
	if err != nil {
		return fmt.Errorf("marshal settings: %w", err)
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO tenants (id, slug, name, telegram_bot_token, system_prompt,
		                     llm_config, settings, is_active)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		t.ID, t.Slug, t.Name, t.TelegramBotToken, t.SystemPrompt,
		llmJSON, settingsJSON, t.IsActive,
	)
	if err != nil {
		return fmt.Errorf("create tenant: %w", err)
	}
	return nil
}

func (r *tenantRepo) Update(ctx context.Context, t *domain.Tenant) error {
	llmJSON, err := json.Marshal(t.LLMConfig)
	if err != nil {
		return fmt.Errorf("marshal llm_config: %w", err)
	}
	settingsJSON, err := json.Marshal(t.Settings)
	if err != nil {
		return fmt.Errorf("marshal settings: %w", err)
	}

	_, err = r.pool.Exec(ctx, `
		UPDATE tenants
		SET slug=$1, name=$2, telegram_bot_token=$3, system_prompt=$4,
		    llm_config=$5, settings=$6, is_active=$7, updated_at=NOW()
		WHERE id=$8`,
		t.Slug, t.Name, t.TelegramBotToken, t.SystemPrompt,
		llmJSON, settingsJSON, t.IsActive, t.ID,
	)
	if err != nil {
		return fmt.Errorf("update tenant: %w", err)
	}
	return nil
}

type tenantScanner interface {
	Scan(dest ...any) error
}

func scanTenant(s tenantScanner) (*domain.Tenant, error) {
	var t domain.Tenant
	var llmJSON, settingsJSON []byte

	err := s.Scan(
		&t.ID, &t.Slug, &t.Name, &t.TelegramBotToken, &t.SystemPrompt,
		&llmJSON, &settingsJSON, &t.IsActive, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("scan tenant: %w", err)
	}

	if err := json.Unmarshal(llmJSON, &t.LLMConfig); err != nil {
		return nil, fmt.Errorf("unmarshal llm_config: %w", err)
	}
	if err := json.Unmarshal(settingsJSON, &t.Settings); err != nil {
		return nil, fmt.Errorf("unmarshal settings: %w", err)
	}

	return &t, nil
}
