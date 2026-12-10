package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"order-stock-app/backend/internal/domain"
)

type OrderRepository struct {
	db DBTX
}

func NewOrderRepository(db DBTX) *OrderRepository { return &OrderRepository{db: db} }

func (r *OrderRepository) WithTx(tx pgx.Tx) *OrderRepository { return &OrderRepository{db: tx} }

const orderSelect = `
	SELECT o.id, o.user_id, u.name, o.status, o.total_items, o.total_amount,
	       o.created_at, o.cancelled_at
	FROM orders o
	JOIN users u ON u.id = o.user_id`

func scanOrder(row pgx.Row) (domain.Order, error) {
	var o domain.Order
	err := row.Scan(&o.ID, &o.UserID, &o.UserName, &o.Status, &o.TotalItems, &o.TotalAmount,
		&o.CreatedAt, &o.CancelledAt)
	return o, err
}

type CreateOrderParams struct {
	UserID      int64
	TotalItems  int
	TotalAmount int64
	Items       []CreateOrderItemParams
}

type CreateOrderItemParams struct {
	ProductID   int64
	ProductName string
	UnitPrice   int64
	Quantity    int
	Subtotal    int64
}

// Create inserts the order header and its items. Must run in the same
// transaction as the stock deduction so both succeed or fail together.
func (r *OrderRepository) Create(ctx context.Context, p CreateOrderParams) (int64, error) {
	var orderID int64
	err := r.db.QueryRow(ctx, `
		INSERT INTO orders (user_id, status, total_items, total_amount)
		VALUES ($1, $2, $3, $4)
		RETURNING id`,
		p.UserID, domain.OrderStatusCompleted, p.TotalItems, p.TotalAmount).Scan(&orderID)
	if err != nil {
		return 0, fmt.Errorf("insert order: %w", err)
	}

	for _, it := range p.Items {
		_, err := r.db.Exec(ctx, `
			INSERT INTO order_items (order_id, product_id, product_name, unit_price, quantity, subtotal)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			orderID, it.ProductID, it.ProductName, it.UnitPrice, it.Quantity, it.Subtotal)
		if err != nil {
			return 0, fmt.Errorf("insert order item: %w", err)
		}
	}
	return orderID, nil
}

// GetByID returns the order with its items.
func (r *OrderRepository) GetByID(ctx context.Context, id int64) (domain.Order, error) {
	order, err := scanOrder(r.db.QueryRow(ctx, orderSelect+` WHERE o.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Order{}, domain.ErrOrderNotFound
	}
	if err != nil {
		return domain.Order{}, fmt.Errorf("get order: %w", err)
	}

	order.Items, err = r.ListItems(ctx, id)
	if err != nil {
		return domain.Order{}, err
	}
	return order, nil
}

// ListItems returns an order's items sorted by product id (the same order
// products are locked in, which keeps cancellation deadlock-free).
func (r *OrderRepository) ListItems(ctx context.Context, orderID int64) ([]domain.OrderItem, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, product_id, product_name, unit_price, quantity, subtotal
		FROM order_items
		WHERE order_id = $1
		ORDER BY product_id`, orderID)
	if err != nil {
		return nil, fmt.Errorf("list order items: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.OrderItem, error) {
		var it domain.OrderItem
		err := row.Scan(&it.ID, &it.ProductID, &it.ProductName, &it.UnitPrice, &it.Quantity, &it.Subtotal)
		return it, err
	})
	if err != nil {
		return nil, fmt.Errorf("scan order items: %w", err)
	}
	return items, nil
}

type ListOrdersParams struct {
	UserID *int64
	Status *domain.OrderStatus
	Limit  int
	Offset int
}

// List returns order summaries (without items), newest first.
func (r *OrderRepository) List(ctx context.Context, p ListOrdersParams) ([]domain.Order, error) {
	var (
		conds []string
		args  []any
	)
	if p.UserID != nil {
		args = append(args, *p.UserID)
		conds = append(conds, fmt.Sprintf("o.user_id = $%d", len(args)))
	}
	if p.Status != nil {
		args = append(args, *p.Status)
		conds = append(conds, fmt.Sprintf("o.status = $%d", len(args)))
	}

	query := orderSelect
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	args = append(args, p.Limit, p.Offset)
	query += fmt.Sprintf(" ORDER BY o.created_at DESC, o.id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args))

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	orders, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Order, error) {
		return scanOrder(row)
	})
	if err != nil {
		return nil, fmt.Errorf("scan orders: %w", err)
	}
	return orders, nil
}

// MarkCancelled flips a COMPLETED order to CANCELLED and reports whether it
// did. The status condition makes this the idempotency guard: when two
// cancellations race, the second one blocks on the row lock, then re-checks
// the WHERE clause against the committed row, matches nothing and returns
// false, so stock can only ever be restored once.
func (r *OrderRepository) MarkCancelled(ctx context.Context, id int64) (bool, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE orders
		SET status = $2, cancelled_at = now()
		WHERE id = $1 AND status = $3`,
		id, domain.OrderStatusCancelled, domain.OrderStatusCompleted)
	if err != nil {
		return false, fmt.Errorf("cancel order: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

func (r *OrderRepository) Exists(ctx context.Context, id int64) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM orders WHERE id = $1)`, id).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check order exists: %w", err)
	}
	return exists, nil
}
