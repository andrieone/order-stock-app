package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"order-stock-app/backend/internal/domain"
)

const productColumns = `id, sku, name, price, stock, created_at, updated_at`

type ProductRepository struct {
	db DBTX
}

func NewProductRepository(db DBTX) *ProductRepository { return &ProductRepository{db: db} }

func (r *ProductRepository) WithTx(tx pgx.Tx) *ProductRepository { return &ProductRepository{db: tx} }

func scanProduct(row pgx.Row) (domain.Product, error) {
	var p domain.Product
	err := row.Scan(&p.ID, &p.SKU, &p.Name, &p.Price, &p.Stock, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

func (r *ProductRepository) List(ctx context.Context) ([]domain.Product, error) {
	rows, err := r.db.Query(ctx, `SELECT `+productColumns+` FROM products ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	products, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Product, error) {
		return scanProduct(row)
	})
	if err != nil {
		return nil, fmt.Errorf("scan products: %w", err)
	}
	return products, nil
}

func (r *ProductRepository) GetByID(ctx context.Context, id int64) (domain.Product, error) {
	p, err := scanProduct(r.db.QueryRow(ctx, `SELECT `+productColumns+` FROM products WHERE id = $1`, id))
	return p, mapProductErr(err, "get product")
}

type CreateProductParams struct {
	SKU   string
	Name  string
	Price int64
	Stock int
}

func (r *ProductRepository) Create(ctx context.Context, p CreateProductParams) (domain.Product, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO products (sku, name, price, stock)
		VALUES ($1, $2, $3, $4)
		RETURNING `+productColumns,
		p.SKU, p.Name, p.Price, p.Stock)
	product, err := scanProduct(row)
	return product, mapProductErr(err, "create product")
}

// UpdateProductParams: nil fields are left unchanged.
type UpdateProductParams struct {
	Name  *string
	Price *int64
	Stock *int
}

// Update is a single statement, so it is atomic and takes the row lock for
// its duration; it cannot interleave with an order's stock deduction.
func (r *ProductRepository) Update(ctx context.Context, id int64, p UpdateProductParams) (domain.Product, error) {
	row := r.db.QueryRow(ctx, `
		UPDATE products
		SET name       = COALESCE($2, name),
		    price      = COALESCE($3, price),
		    stock      = COALESCE($4, stock),
		    updated_at = now()
		WHERE id = $1
		RETURNING `+productColumns,
		id, p.Name, p.Price, p.Stock)
	product, err := scanProduct(row)
	return product, mapProductErr(err, "update product")
}

// AddStock increments stock relative to its current value. Because the
// arithmetic happens in SQL, concurrent orders and restocks never overwrite
// each other's changes (no lost updates).
func (r *ProductRepository) AddStock(ctx context.Context, id int64, quantity int) (domain.Product, error) {
	row := r.db.QueryRow(ctx, `
		UPDATE products
		SET stock = stock + $2, updated_at = now()
		WHERE id = $1
		RETURNING `+productColumns,
		id, quantity)
	product, err := scanProduct(row)
	return product, mapProductErr(err, "restock product")
}

// LockByIDs row-locks the given products until the surrounding transaction
// ends. Rows are locked in ascending id order (the lock is applied after the
// sort), so two transactions locking overlapping product sets always acquire
// locks in the same order and cannot deadlock each other.
// Must be called inside a transaction.
func (r *ProductRepository) LockByIDs(ctx context.Context, ids []int64) ([]domain.Product, error) {
	rows, err := r.db.Query(ctx, `
		SELECT `+productColumns+`
		FROM products
		WHERE id = ANY($1)
		ORDER BY id
		FOR UPDATE`, ids)
	if err != nil {
		return nil, fmt.Errorf("lock products: %w", err)
	}
	products, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Product, error) {
		return scanProduct(row)
	})
	if err != nil {
		return nil, fmt.Errorf("scan locked products: %w", err)
	}
	return products, nil
}

// DeductStock subtracts quantity only if enough stock is available. The
// service already checked stock under a row lock; the `stock >= $2` guard is
// defense in depth so this statement can never oversell on its own.
func (r *ProductRepository) DeductStock(ctx context.Context, id int64, quantity int) (domain.Product, error) {
	row := r.db.QueryRow(ctx, `
		UPDATE products
		SET stock = stock - $2, updated_at = now()
		WHERE id = $1 AND stock >= $2
		RETURNING `+productColumns,
		id, quantity)
	product, err := scanProduct(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Product{}, domain.ErrInsufficientStock
	}
	return product, mapProductErr(err, "deduct stock")
}

func mapProductErr(err error, op string) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, pgx.ErrNoRows):
		return domain.ErrProductNotFound
	case pgErrorCode(err) == pgUniqueViolation:
		return domain.ErrSKUAlreadyExists
	case pgErrorCode(err) == pgNumericOutOfRange:
		return domain.NewValidationError("Resulting stock exceeds the maximum allowed value", nil)
	default:
		return fmt.Errorf("%s: %w", op, err)
	}
}
