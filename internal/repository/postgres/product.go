package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"github.com/warenikov/chat_bot/internal/domain"
	"github.com/warenikov/chat_bot/internal/repository"
)

type productRepo struct {
	pool *pgxpool.Pool
}

// NewProductRepository creates a PostgreSQL-backed ProductRepository.
func NewProductRepository(pool *pgxpool.Pool) repository.ProductRepository {
	return &productRepo{pool: pool}
}

const productSelect = `
	SELECT id, tenant_id, external_id, name, description, composition,
	       image_url, price, currency, is_available, attributes,
	       created_at, updated_at
	FROM products`

func (r *productRepo) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Product, error) {
	row := r.pool.QueryRow(ctx, productSelect+` WHERE tenant_id=$1 AND id=$2`, tenantID, id)
	return scanProduct(row)
}

func (r *productRepo) Create(ctx context.Context, p *domain.Product) error {
	attrsJSON, err := json.Marshal(p.Attributes)
	if err != nil {
		return fmt.Errorf("marshal attributes: %w", err)
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO products (id, tenant_id, external_id, name, description, composition,
		                      image_url, price, currency, is_available, attributes)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		p.ID, p.TenantID, nilIfEmpty(p.ExternalID), p.Name, p.Description, p.Composition,
		p.ImageURL, p.Price, p.Currency, p.IsAvailable, attrsJSON,
	)
	if err != nil {
		return fmt.Errorf("create product: %w", err)
	}
	return nil
}

func (r *productRepo) Update(ctx context.Context, p *domain.Product) error {
	attrsJSON, err := json.Marshal(p.Attributes)
	if err != nil {
		return fmt.Errorf("marshal attributes: %w", err)
	}

	_, err = r.pool.Exec(ctx, `
		UPDATE products
		SET external_id=$1, name=$2, description=$3, composition=$4,
		    image_url=$5, price=$6, currency=$7, is_available=$8,
		    attributes=$9, updated_at=NOW()
		WHERE tenant_id=$10 AND id=$11`,
		nilIfEmpty(p.ExternalID), p.Name, p.Description, p.Composition,
		p.ImageURL, p.Price, p.Currency, p.IsAvailable,
		attrsJSON, p.TenantID, p.ID,
	)
	if err != nil {
		return fmt.Errorf("update product: %w", err)
	}
	return nil
}

func (r *productRepo) Delete(ctx context.Context, tenantID, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM products WHERE tenant_id=$1 AND id=$2`, tenantID, id)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	return nil
}

func (r *productRepo) List(ctx context.Context, tenantID uuid.UUID, filter domain.ProductFilter) (domain.SearchResult, error) {
	args := []any{tenantID}
	conds := []string{"tenant_id=$1"}
	idx := 2

	if filter.Query != "" {
		conds = append(conds, fmt.Sprintf(
			"(search_vector @@ plainto_tsquery('russian', $%d) OR similarity(name, $%d) > 0.2)",
			idx, idx,
		))
		args = append(args, filter.Query)
		idx++
	}
	if filter.IsAvailable != nil {
		conds = append(conds, fmt.Sprintf("is_available=$%d", idx))
		args = append(args, *filter.IsAvailable)
		idx++
	}
	if filter.MinPrice != nil {
		conds = append(conds, fmt.Sprintf("price >= $%d", idx))
		args = append(args, filter.MinPrice)
		idx++
	}
	if filter.MaxPrice != nil {
		conds = append(conds, fmt.Sprintf("price <= $%d", idx))
		args = append(args, filter.MaxPrice)
		idx++
	}

	where := "WHERE " + strings.Join(conds, " AND ")

	// Count total.
	var total int
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM products `+where, args...,
	).Scan(&total); err != nil {
		return domain.SearchResult{}, fmt.Errorf("count products: %w", err)
	}

	// Fetch page.
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	args = append(args, limit, filter.Offset)
	rows, err := r.pool.Query(ctx,
		productSelect+` `+where+
			fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, idx, idx+1),
		args...,
	)
	if err != nil {
		return domain.SearchResult{}, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return domain.SearchResult{}, err
		}
		products = append(products, *p)
	}
	if err := rows.Err(); err != nil {
		return domain.SearchResult{}, err
	}

	return domain.SearchResult{Products: products, Total: total, QueryUsed: filter.Query}, nil
}

func (r *productRepo) SearchFTS(ctx context.Context, tenantID uuid.UUID, query string, limit int) ([]domain.Product, error) {
	if limit <= 0 {
		limit = 15
	}

	rows, err := r.pool.Query(ctx, `
		SELECT p.id, p.tenant_id, p.external_id, p.name, p.description, p.composition,
		       p.image_url, p.price, p.currency, p.is_available, p.attributes,
		       p.created_at, p.updated_at
		FROM products p, plainto_tsquery('russian', $2) q
		WHERE p.tenant_id=$1
		  AND p.is_available=true
		  AND (p.search_vector @@ q OR similarity(p.name, $2) > 0.2)
		ORDER BY ts_rank(p.search_vector, q) DESC, similarity(p.name, $2) DESC
		LIMIT $3`,
		tenantID, query, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("fts search: %w", err)
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, *p)
	}
	return products, rows.Err()
}

func (r *productRepo) BulkUpsert(ctx context.Context, tenantID uuid.UUID, products []domain.Product) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	for _, p := range products {
		attrsJSON, err := json.Marshal(p.Attributes)
		if err != nil {
			return fmt.Errorf("marshal attributes: %w", err)
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO products (id, tenant_id, external_id, name, description,
			                      composition, image_url, price, currency,
			                      is_available, attributes)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
			ON CONFLICT (tenant_id, external_id)
			DO UPDATE SET
				name=EXCLUDED.name,
				description=EXCLUDED.description,
				composition=EXCLUDED.composition,
				image_url=EXCLUDED.image_url,
				price=EXCLUDED.price,
				currency=EXCLUDED.currency,
				is_available=EXCLUDED.is_available,
				attributes=EXCLUDED.attributes,
				updated_at=NOW()`,
			p.ID, tenantID, nilIfEmpty(p.ExternalID), p.Name, p.Description,
			p.Composition, p.ImageURL, p.Price, p.Currency, p.IsAvailable, attrsJSON,
		)
		if err != nil {
			return fmt.Errorf("upsert product %s: %w", p.ExternalID, err)
		}
	}

	return tx.Commit(ctx)
}

type productScanner interface {
	Scan(dest ...any) error
}

func scanProduct(s productScanner) (*domain.Product, error) {
	var p domain.Product
	var attrsJSON []byte
	var price *decimal.Decimal
	var externalID *string

	err := s.Scan(
		&p.ID, &p.TenantID, &externalID, &p.Name, &p.Description, &p.Composition,
		&p.ImageURL, &price, &p.Currency, &p.IsAvailable, &attrsJSON,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("scan product: %w", err)
	}

	if externalID != nil {
		p.ExternalID = *externalID
	}
	if price != nil {
		p.Price = *price
	}
	if err := json.Unmarshal(attrsJSON, &p.Attributes); err != nil {
		return nil, fmt.Errorf("unmarshal attributes: %w", err)
	}

	return &p, nil
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
