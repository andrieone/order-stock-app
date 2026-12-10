package service

import (
	"context"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"order-stock-app/backend/internal/database"
	"order-stock-app/backend/internal/domain"
	"order-stock-app/backend/internal/repository"
)

const (
	defaultOrderListLimit = 50
	maxOrderListLimit     = 100
)

type OrderService struct {
	pool     *pgxpool.Pool
	users    *repository.UserRepository
	products *repository.ProductRepository
	orders   *repository.OrderRepository
}

func NewOrderService(
	pool *pgxpool.Pool,
	users *repository.UserRepository,
	products *repository.ProductRepository,
	orders *repository.OrderRepository,
) *OrderService {
	return &OrderService{pool: pool, users: users, products: products, orders: orders}
}

type CreateOrderInput struct {
	UserID int64
	Items  []OrderLineInput
}

type OrderLineInput struct {
	ProductID int64
	Quantity  int
}

type ListOrdersInput struct {
	UserID *int64
	Status *domain.OrderStatus
	Limit  int
	Offset int
}

// Create places an order and deducts stock in a single transaction:
//
//  1. Lock every requested product row (ascending id order -> no deadlocks).
//  2. Check all lines against the locked stock; if any line is short, fail
//     with every shortage listed and roll back, so no stock is deducted.
//  3. Deduct stock and insert the order with prices taken from the DB.
//
// Concurrent orders for the same product queue on the row lock, so each one
// sees the stock left by the previous one and overselling is impossible.
func (s *OrderService) Create(ctx context.Context, in CreateOrderInput) (domain.OrderResult, error) {
	lines, err := normalizeLines(in.Items)
	if err != nil {
		return domain.OrderResult{}, err
	}

	var result domain.OrderResult
	err = database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		users, products, orders := s.users.WithTx(tx), s.products.WithTx(tx), s.orders.WithTx(tx)

		exists, err := users.Exists(ctx, in.UserID)
		if err != nil {
			return err
		}
		if !exists {
			return domain.ErrUserNotFound
		}

		ids := make([]int64, len(lines))
		for i, l := range lines {
			ids[i] = l.ProductID
		}
		locked, err := products.LockByIDs(ctx, ids)
		if err != nil {
			return err
		}
		byID := make(map[int64]domain.Product, len(locked))
		for _, p := range locked {
			byID[p.ID] = p
		}

		var missing []int64
		var shortages []domain.StockShortage
		for _, l := range lines {
			p, ok := byID[l.ProductID]
			if !ok {
				missing = append(missing, l.ProductID)
				continue
			}
			if p.Stock < l.Quantity {
				shortages = append(shortages, domain.StockShortage{
					ProductID: p.ID, ProductName: p.Name, Requested: l.Quantity, Available: p.Stock,
				})
			}
		}
		if len(missing) > 0 {
			return domain.NewProductsNotFoundError(missing)
		}
		if len(shortages) > 0 {
			return domain.NewInsufficientStockError(shortages)
		}

		params := repository.CreateOrderParams{UserID: in.UserID}
		updated := make([]domain.Product, 0, len(lines))
		for _, l := range lines {
			p := byID[l.ProductID]
			after, err := products.DeductStock(ctx, p.ID, l.Quantity)
			if err != nil {
				return err
			}
			updated = append(updated, after)

			subtotal := p.Price * int64(l.Quantity)
			params.TotalItems += l.Quantity
			params.TotalAmount += subtotal
			params.Items = append(params.Items, repository.CreateOrderItemParams{
				ProductID: p.ID, ProductName: p.Name, UnitPrice: p.Price,
				Quantity: l.Quantity, Subtotal: subtotal,
			})
		}

		orderID, err := orders.Create(ctx, params)
		if err != nil {
			return err
		}
		order, err := orders.GetByID(ctx, orderID)
		if err != nil {
			return err
		}
		result = domain.OrderResult{Order: order, Products: updated}
		return nil
	})
	if err != nil {
		return domain.OrderResult{}, err
	}
	return result, nil
}

// Cancel cancels a COMPLETED order and returns its stock, in one transaction.
// The status flip is a conditional UPDATE (see OrderRepository.MarkCancelled),
// which makes cancellation idempotent: only the first request restores stock;
// any later or concurrent request gets ORDER_ALREADY_CANCELLED.
func (s *OrderService) Cancel(ctx context.Context, id int64) (domain.OrderResult, error) {
	var result domain.OrderResult
	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		products, orders := s.products.WithTx(tx), s.orders.WithTx(tx)

		cancelled, err := orders.MarkCancelled(ctx, id)
		if err != nil {
			return err
		}
		if !cancelled {
			exists, err := orders.Exists(ctx, id)
			if err != nil {
				return err
			}
			if !exists {
				return domain.ErrOrderNotFound
			}
			return domain.ErrOrderAlreadyCancelled
		}

		// Items come back sorted by product id, matching the lock order used
		// when creating orders.
		items, err := orders.ListItems(ctx, id)
		if err != nil {
			return err
		}
		updated := make([]domain.Product, 0, len(items))
		for _, it := range items {
			p, err := products.AddStock(ctx, it.ProductID, it.Quantity)
			if err != nil {
				return err
			}
			updated = append(updated, p)
		}

		order, err := orders.GetByID(ctx, id)
		if err != nil {
			return err
		}
		result = domain.OrderResult{Order: order, Products: updated}
		return nil
	})
	if err != nil {
		return domain.OrderResult{}, err
	}
	return result, nil
}

func (s *OrderService) Get(ctx context.Context, id int64) (domain.Order, error) {
	return s.orders.GetByID(ctx, id)
}

func (s *OrderService) List(ctx context.Context, in ListOrdersInput) ([]domain.Order, error) {
	limit := in.Limit
	if limit <= 0 {
		limit = defaultOrderListLimit
	}
	limit = min(limit, maxOrderListLimit)

	return s.orders.List(ctx, repository.ListOrdersParams{
		UserID: in.UserID, Status: in.Status, Limit: limit, Offset: max(in.Offset, 0),
	})
}

// normalizeLines validates order lines, merges duplicate products into one
// line and sorts by product id (the lock order).
func normalizeLines(items []OrderLineInput) ([]OrderLineInput, error) {
	if len(items) == 0 {
		return nil, domain.NewValidationError("Order must contain at least one item", nil)
	}

	qtyByProduct := make(map[int64]int, len(items))
	for _, it := range items {
		if it.ProductID <= 0 || it.Quantity <= 0 {
			return nil, domain.NewValidationError("Each item needs a valid product_id and a quantity greater than 0", nil)
		}
		qtyByProduct[it.ProductID] += it.Quantity
	}

	lines := make([]OrderLineInput, 0, len(qtyByProduct))
	for id, qty := range qtyByProduct {
		lines = append(lines, OrderLineInput{ProductID: id, Quantity: qty})
	}
	sort.Slice(lines, func(i, j int) bool { return lines[i].ProductID < lines[j].ProductID })
	return lines, nil
}
