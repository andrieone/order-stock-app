package integration

import (
	"errors"
	"testing"

	"order-stock-app/backend/internal/domain"
	"order-stock-app/backend/internal/service"
)

// Spec: initial stock 10, order qty 3 -> remaining stock 7.
func TestCreateOrder_DeductsStock(t *testing.T) {
	f := newFixture(t)
	p := f.createProduct(t, "P-1", 1000, 10)

	res, err := f.orders.Create(f.ctx, f.order(line(p, 3)))
	if err != nil {
		t.Fatalf("create order: %v", err)
	}

	if got := f.stock(t, p); got != 7 {
		t.Errorf("stock = %d, want 7", got)
	}
	if res.Order.Status != domain.OrderStatusCompleted {
		t.Errorf("status = %s, want COMPLETED", res.Order.Status)
	}
	if res.Order.TotalItems != 3 || res.Order.TotalAmount != 3000 {
		t.Errorf("totals = %d items / %d amount, want 3 / 3000", res.Order.TotalItems, res.Order.TotalAmount)
	}
	if len(res.Products) != 1 || res.Products[0].Stock != 7 {
		t.Errorf("response products = %+v, want one product with stock 7", res.Products)
	}
}

// Spec: available stock 2, order qty 5 -> order fails, stock remains 2.
func TestCreateOrder_InsufficientStock_DeductsNothing(t *testing.T) {
	f := newFixture(t)
	p := f.createProduct(t, "P-1", 1000, 2)

	_, err := f.orders.Create(f.ctx, f.order(line(p, 5)))

	if !errors.Is(err, domain.ErrInsufficientStock) {
		t.Fatalf("err = %v, want ErrInsufficientStock", err)
	}
	var de *domain.Error
	if errors.As(err, &de) {
		shortages, _ := de.Details.([]domain.StockShortage)
		if len(shortages) != 1 || shortages[0].Requested != 5 || shortages[0].Available != 2 {
			t.Errorf("details = %+v, want requested 5 / available 2", de.Details)
		}
	}
	if got := f.stock(t, p); got != 2 {
		t.Errorf("stock = %d, want 2", got)
	}
	if n := f.countOrders(t); n != 0 {
		t.Errorf("orders = %d, want 0", n)
	}
}

// One short line must fail the whole order: no stock deducted for any line.
func TestCreateOrder_MultiItem_IsAllOrNothing(t *testing.T) {
	f := newFixture(t)
	plenty := f.createProduct(t, "P-1", 1000, 10)
	scarce := f.createProduct(t, "P-2", 1000, 1)

	_, err := f.orders.Create(f.ctx, f.order(line(plenty, 3), line(scarce, 2)))

	if !errors.Is(err, domain.ErrInsufficientStock) {
		t.Fatalf("err = %v, want ErrInsufficientStock", err)
	}
	if got := f.stock(t, plenty); got != 10 {
		t.Errorf("in-stock product = %d, want untouched 10", got)
	}
	if got := f.stock(t, scarce); got != 1 {
		t.Errorf("scarce product = %d, want untouched 1", got)
	}
	if n := f.countOrders(t); n != 0 {
		t.Errorf("orders = %d, want 0", n)
	}
}

func TestCreateOrder_MergesDuplicateLines(t *testing.T) {
	f := newFixture(t)
	p := f.createProduct(t, "P-1", 500, 10)

	res, err := f.orders.Create(f.ctx, f.order(line(p, 2), line(p, 3)))
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if len(res.Order.Items) != 1 || res.Order.Items[0].Quantity != 5 {
		t.Errorf("items = %+v, want a single line of quantity 5", res.Order.Items)
	}
	if got := f.stock(t, p); got != 5 {
		t.Errorf("stock = %d, want 5", got)
	}
}

func TestCreateOrder_UnknownUserOrProduct(t *testing.T) {
	f := newFixture(t)
	p := f.createProduct(t, "P-1", 500, 10)

	_, err := f.orders.Create(f.ctx, service.CreateOrderInput{UserID: 9999, Items: []service.OrderLineInput{line(p, 1)}})
	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Errorf("unknown user: err = %v, want ErrUserNotFound", err)
	}

	_, err = f.orders.Create(f.ctx, f.order(line(p, 1), line(9999, 1)))
	if !errors.Is(err, domain.ErrProductNotFound) {
		t.Errorf("unknown product: err = %v, want ErrProductNotFound", err)
	}
	if got := f.stock(t, p); got != 10 {
		t.Errorf("stock = %d, want untouched 10", got)
	}
}

// Order items keep the price at order time even if the product changes later.
func TestOrderItems_SnapshotPrice(t *testing.T) {
	f := newFixture(t)
	p := f.createProduct(t, "P-1", 1000, 10)

	res, err := f.orders.Create(f.ctx, f.order(line(p, 1)))
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	newPrice := int64(9999)
	if _, err := f.products.Update(f.ctx, p, service.UpdateProductInput{Price: &newPrice}); err != nil {
		t.Fatalf("update price: %v", err)
	}

	order, err := f.orders.Get(f.ctx, res.Order.ID)
	if err != nil {
		t.Fatalf("get order: %v", err)
	}
	if order.Items[0].UnitPrice != 1000 || order.TotalAmount != 1000 {
		t.Errorf("unit price %d / total %d, want 1000 / 1000", order.Items[0].UnitPrice, order.TotalAmount)
	}
}

// Spec: remaining stock 7, order of 3 cancelled -> available stock 10.
func TestCancelOrder_RestoresStock(t *testing.T) {
	f := newFixture(t)
	p := f.createProduct(t, "P-1", 1000, 10)
	res, err := f.orders.Create(f.ctx, f.order(line(p, 3)))
	if err != nil {
		t.Fatalf("create order: %v", err)
	}

	cancelled, err := f.orders.Cancel(f.ctx, res.Order.ID)
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}

	if got := f.stock(t, p); got != 10 {
		t.Errorf("stock = %d, want 10", got)
	}
	if cancelled.Order.Status != domain.OrderStatusCancelled || cancelled.Order.CancelledAt == nil {
		t.Errorf("order = %+v, want CANCELLED with cancelled_at", cancelled.Order)
	}
	if len(cancelled.Products) != 1 || cancelled.Products[0].Stock != 10 {
		t.Errorf("response products = %+v, want one product with stock 10", cancelled.Products)
	}
}

// Spec: cancelling an already-cancelled order must not return stock again.
func TestCancelOrder_IsIdempotent(t *testing.T) {
	f := newFixture(t)
	p := f.createProduct(t, "P-1", 1000, 10)
	res, err := f.orders.Create(f.ctx, f.order(line(p, 3)))
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	if _, err := f.orders.Cancel(f.ctx, res.Order.ID); err != nil {
		t.Fatalf("first cancel: %v", err)
	}

	_, err = f.orders.Cancel(f.ctx, res.Order.ID)

	if !errors.Is(err, domain.ErrOrderAlreadyCancelled) {
		t.Fatalf("second cancel err = %v, want ErrOrderAlreadyCancelled", err)
	}
	if got := f.stock(t, p); got != 10 {
		t.Errorf("stock = %d, want 10 (not restored twice)", got)
	}
}

func TestCancelOrder_NotFound(t *testing.T) {
	f := newFixture(t)
	if _, err := f.orders.Cancel(f.ctx, 9999); !errors.Is(err, domain.ErrOrderNotFound) {
		t.Errorf("err = %v, want ErrOrderNotFound", err)
	}
}
