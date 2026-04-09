package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository"
)

type dialogRepo struct {
	pool *pgxpool.Pool
}

// NewDialogRepository creates a PostgreSQL-backed DialogRepository.
func NewDialogRepository(pool *pgxpool.Pool) repository.DialogRepository {
	return &dialogRepo{pool: pool}
}

func (r *dialogRepo) GetOrCreateActive(ctx context.Context, tenantID, userID uuid.UUID) (*domain.Dialog, error) {
	var d domain.Dialog

	err := r.pool.QueryRow(ctx, `
		SELECT id, tenant_id, user_id, is_active, created_at, updated_at
		FROM dialogs
		WHERE tenant_id=$1 AND user_id=$2 AND is_active=true
		ORDER BY created_at DESC LIMIT 1`,
		tenantID, userID,
	).Scan(&d.ID, &d.TenantID, &d.UserID, &d.IsActive, &d.CreatedAt, &d.UpdatedAt)

	if err == nil {
		return &d, nil
	}

	// Create new dialog.
	d = domain.Dialog{
		ID:       uuid.New(),
		TenantID: tenantID,
		UserID:   userID,
		IsActive: true,
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO dialogs (id, tenant_id, user_id, is_active) VALUES ($1,$2,$3,$4)`,
		d.ID, d.TenantID, d.UserID, d.IsActive,
	)
	if err != nil {
		return nil, fmt.Errorf("create dialog: %w", err)
	}

	return &d, nil
}

func (r *dialogRepo) GetHistory(ctx context.Context, dialogID uuid.UUID, limit int) ([]domain.Message, error) {
	if limit <= 0 {
		limit = 20
	}

	// Fetch last N messages ordered oldest-first for LLM context.
	rows, err := r.pool.Query(ctx, `
		SELECT id, dialog_id, tenant_id, role, content, token_count, metadata, created_at
		FROM (
			SELECT * FROM messages WHERE dialog_id=$1
			ORDER BY created_at DESC LIMIT $2
		) sub ORDER BY created_at ASC`,
		dialogID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("get history: %w", err)
	}
	defer rows.Close()

	var messages []domain.Message
	for rows.Next() {
		var m domain.Message
		var metaJSON []byte

		if err := rows.Scan(
			&m.ID, &m.DialogID, &m.TenantID, &m.Role, &m.Content,
			&m.TokenCount, &metaJSON, &m.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}

		if len(metaJSON) > 0 {
			if err := json.Unmarshal(metaJSON, &m.Metadata); err != nil {
				return nil, fmt.Errorf("unmarshal message metadata: %w", err)
			}
		}

		messages = append(messages, m)
	}
	return messages, rows.Err()
}

func (r *dialogRepo) AddMessage(ctx context.Context, msg *domain.Message) error {
	metaJSON, err := json.Marshal(msg.Metadata)
	if err != nil {
		return fmt.Errorf("marshal message metadata: %w", err)
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO messages (id, dialog_id, tenant_id, role, content, token_count, metadata)
		VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		msg.ID, msg.DialogID, msg.TenantID, msg.Role, msg.Content, msg.TokenCount, metaJSON,
	)
	if err != nil {
		return fmt.Errorf("add message: %w", err)
	}
	return nil
}

func (r *dialogRepo) CloseDialog(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE dialogs SET is_active=false, updated_at=NOW() WHERE id=$1`, id,
	)
	if err != nil {
		return fmt.Errorf("close dialog: %w", err)
	}
	return nil
}
