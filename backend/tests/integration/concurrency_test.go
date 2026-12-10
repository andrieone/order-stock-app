package integration

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"order-stock-app/backend/internal/domain"
)

// runConcurrently starts n goroutines that wait on a shared gate, then fire
// at the same moment to maximize contention.
func runConcurrently(n int, fn func(i int)) {
	var wg sync.WaitGroup
	gate := make(chan struct{})
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-gate
			fn(i)
		}()
	}
	close(gate)
	wg.Wait()
}

// 20 buyers race for 10 units: exactly 10 must succeed and stock must end
// at 0, never negative, with no oversold orders.
func TestConcurrentOrders_NeverOversell(t *testing.T) {
	f := newFixture(t)
	p := f.createProduct(t, "P-1", 1000, 10)

	var ok, insufficient, other atomic.Int32
	runConcurrently(20, func(int) {
		_, err := f.orders.Create(f.ctx, f.order(line(p, 1)))
		switch {
		case err == nil:
			ok.Add(1)
		case errors.Is(err, domain.ErrInsufficientStock):
			insufficient.Add(1)
		default:
			other.Add(1)
			t.Errorf("unexpected error: %v", err)
		}
	})

	if ok.Load() != 10 || insufficient.Load() != 10 || other.Load() != 0 {
		t.Errorf("succeeded=%d insufficient=%d other=%d, want 10/10/0", ok.Load(), insufficient.Load(), other.Load())
	}
	if got := f.stock(t, p); got != 0 {
		t.Errorf("stock = %d, want 0", got)
	}
	if n := f.countOrders(t); n != 10 {
		t.Errorf("orders = %d, want 10", n)
	}
}

// 10 simultaneous cancels of the same order: exactly one restores stock.
func TestConcurrentCancels_RestoreStockOnce(t *testing.T) {
	f := newFixture(t)
	p := f.createProduct(t, "P-1", 1000, 10)
	res, err := f.orders.Create(f.ctx, f.order(line(p, 5)))
	if err != nil {
		t.Fatalf("create order: %v", err)
	}

	var ok, already atomic.Int32
	runConcurrently(10, func(int) {
		_, err := f.orders.Cancel(f.ctx, res.Order.ID)
		switch {
		case err == nil:
			ok.Add(1)
		case errors.Is(err, domain.ErrOrderAlreadyCancelled):
			already.Add(1)
		default:
			t.Errorf("unexpected error: %v", err)
		}
	})

	if ok.Load() != 1 || already.Load() != 9 {
		t.Errorf("cancelled=%d already=%d, want 1/9", ok.Load(), already.Load())
	}
	if got := f.stock(t, p); got != 10 {
		t.Errorf("stock = %d, want 10 (restored exactly once)", got)
	}
}

// Orders listing the same products in opposite order would deadlock if locks
// were taken in request order. Sorted locking means all of them succeed.
func TestConcurrentOrders_OppositeItemOrder_NoDeadlock(t *testing.T) {
	f := newFixture(t)
	a := f.createProduct(t, "P-A", 100, 100)
	b := f.createProduct(t, "P-B", 100, 100)

	runConcurrently(50, func(i int) {
		in := f.order(line(a, 1), line(b, 1))
		if i%2 == 1 {
			in = f.order(line(b, 1), line(a, 1))
		}
		if _, err := f.orders.Create(f.ctx, in); err != nil {
			t.Errorf("order %d: %v", i, err)
		}
	})

	if ga, gb := f.stock(t, a), f.stock(t, b); ga != 50 || gb != 50 {
		t.Errorf("stock A=%d B=%d, want 50/50", ga, gb)
	}
}

// Mixed workload: orders, cancels and restocks all at once. Whatever the
// interleaving, stock must equal
//
//	initial + restocked - quantity held by still-COMPLETED orders.
func TestConcurrentMixedWorkload_StockStaysConsistent(t *testing.T) {
	f := newFixture(t)
	const initial = 30
	p := f.createProduct(t, "P-1", 1000, initial)

	// Pre-create orders to cancel during the run (3 orders x 2 units = 6).
	var toCancel []int64
	for range 3 {
		res, err := f.orders.Create(f.ctx, f.order(line(p, 2)))
		if err != nil {
			t.Fatalf("seed order: %v", err)
		}
		toCancel = append(toCancel, res.Order.ID)
	}

	var restocked atomic.Int32
	runConcurrently(40, func(i int) {
		var err error
		switch {
		case i < 6: // two cancel attempts per order: one wins, one is rejected
			_, err = f.orders.Cancel(f.ctx, toCancel[i%3])
			if errors.Is(err, domain.ErrOrderAlreadyCancelled) {
				err = nil
			}
		case i < 12:
			_, err = f.products.Restock(f.ctx, p, 1)
			if err == nil {
				restocked.Add(1)
			}
		default:
			_, err = f.orders.Create(f.ctx, f.order(line(p, 2)))
			if errors.Is(err, domain.ErrInsufficientStock) {
				err = nil
			}
		}
		if err != nil {
			t.Errorf("worker %d: %v", i, err)
		}
	})

	var held int
	err := testPool.QueryRow(f.ctx, `
		SELECT COALESCE(SUM(oi.quantity), 0)
		FROM order_items oi
		JOIN orders o ON o.id = oi.order_id
		WHERE o.status = 'COMPLETED' AND oi.product_id = $1`, p).Scan(&held)
	if err != nil {
		t.Fatalf("sum held quantity: %v", err)
	}

	want := initial + int(restocked.Load()) - held
	if got := f.stock(t, p); got != want || got < 0 {
		t.Errorf("stock = %d, want %d (initial %d + restocked %d - held %d)",
			got, want, initial, restocked.Load(), held)
	}
}
