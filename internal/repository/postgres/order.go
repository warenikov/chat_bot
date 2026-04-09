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

type orderRepo struct {
	pool *pgxpool.Pool
}

// NewOrderRepository creates a PostgreSQL-backed OrderRepository.
func NewOrderRepository(pool *pgxpool.Pool) repository.OrderRepository {
	return &orderRepo{pool: pool}
}

func (r *orderRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Order, error) {
	var o domain.Order
	var metaJSON []byte

	err := r.pool.QueryRow(ctx, `
		SELECT id, tenant_id, user_id, status, total_amount, currency,
		       notes, metadata, created_at, updated_at
		FROM orders WHERE tenant_id=$1 AND id=$2`,
		tenantID, id,
	).Scan(
		&o.ID, &o.TenantID, &o.UserID, &o.Status, &o.TotalAmount, &o.Currency,
		&o.Notes, &metaJSON, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("get order: %w", err)
	}

	if len(metaJSON) > 0 {
		if err := json.Unmarshal(metaJSON, &o.Metadata); err != nil {
			return nil, fmt.Errorf("unmarshal order metadata: %w", err)
		}
	}

	items, err := r.getItems(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	o.Items = items

	return &o, nil
}

func (r *orderRepo) List(ctx context.Context, tenantID uuid.UUID, status domain.OrderStatus, limit, offset int) ([]domain.Order, int, error) {
	args := []any{tenantID}
	cond := "tenant_id=$1"
	if status != "" {
		cond += " AND status=$2"
		args = append(args, status)
	}

	var total int
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM orders WHERE `+cond, args...,
	).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count orders: %w", err)
	}

	args = append(args, limit, offset)
	limitIdx := len(args) - 1
	offsetIdx := len(args)

	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT id, tenant_id, user_id, status, total_amount, currency,
		       notes, metadata, created_at, updated_at
		FROM orders WHERE %s
		ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		cond, limitIdx, offsetIdx,
	), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	var orders []domain.Order
	for rows.Next() {
		var o domain.Order
		var metaJSON []byte

		if err := rows.Scan(
			&o.ID, &o.TenantID, &o.UserID, &o.Status, &o.TotalAmount, &o.Currency,
			&o.Notes, &metaJSON, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan order: %w", err)
		}
		if len(metaJSON) > 0 {
			_ = json.Unmarshal(metaJSON, &o.Metadata)
		}
		orders = append(orders, o)
	}

	return orders, total, rows.Err()
}

func (r *orderRepo) Create(ctx context.Context, o *domain.Order) error {
	metaJSON, err := json.Marshal(o.Metadata)
	if err != nil {
		return fmt.Errorf("marshal order metadata: %w", err)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	_, err = tx.Exec(ctx, `
		INSERT INTO orders (id, tenant_id, user_id, status, total_amount,
		                    currency, notes, metadata)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		o.ID, o.TenantID, o.UserID, o.Status, o.TotalAmount,
		o.Currency, o.Notes, metaJSON,
	)
	if err != nil {
		return fmt.Errorf("create order: %w", err)
	}

	for _, item := range o.Items {
		_, err = tx.Exec(ctx, `
			INSERT INTO order_items (id, order_id, product_id, quantity, price)
			VALUES ($1,$2,$3,$4,$5)`,
			item.ID, o.ID, item.ProductID, item.Quantity, item.Price,
		)
		if err != nil {
			return fmt.Errorf("create order item: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func (r *orderRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.OrderStatus) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE orders SET status=$1, updated_at=NOW() WHERE id=$2`,
		status, id,
	)
	if err != nil {
		return fmt.Errorf("update order status: %w", err)
	}
	return nil
}

func (r *orderRepo) getItems(ctx context.Context, orderID uuid.UUID) ([]domain.OrderItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, order_id, product_id, quantity, price, created_at
		FROM order_items WHERE order_id=$1`, orderID,
	)
	if err != nil {
		return nil, fmt.Errorf("get order items: %w", err)
	}
	defer rows.Close()

	var items []domain.OrderItem
	for rows.Next() {
		var item domain.OrderItem
		if err := rows.Scan(
			&item.ID, &item.OrderID, &item.ProductID, &item.Quantity,
			&item.Price, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
