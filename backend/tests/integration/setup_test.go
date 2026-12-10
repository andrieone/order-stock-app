// Package integration tests the order/stock rules against a real PostgreSQL,
// because row locks, constraints and transaction isolation cannot be
// meaningfully mocked.
//
// Run with TEST_DATABASE_URL pointing at a disposable database (see
// docker-compose.test.yml). Without it every test is skipped.
package integration

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"order-stock-app/backend/internal/database"
	"order-stock-app/backend/internal/repository"
	"order-stock-app/backend/internal/service"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		fmt.Println("TEST_DATABASE_URL not set: skipping integration tests")
		os.Exit(m.Run()) // each test calls t.Skip via newFixture
	}

	ctx := context.Background()
	pool, err := database.Connect(ctx, url)
	if err != nil {
		fmt.Println("connect test database:", err)
		os.Exit(1)
	}
	if err := database.Migrate(url); err != nil {
		fmt.Println("migrate test database:", err)
		os.Exit(1)
	}
	testPool = pool

	code := m.Run()
	pool.Close()
	os.Exit(code)
}

// fixture gives each test a clean database with one user, plus the services
// under test wired exactly as in main.go.
type fixture struct {
	ctx      context.Context
	orders   *service.OrderService
	products *service.ProductService
	userID   int64
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	if testPool == nil {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()

	_, err := testPool.Exec(ctx, `TRUNCATE order_items, orders, products, users RESTART IDENTITY CASCADE`)
	if err != nil {
		t.Fatalf("reset database: %v", err)
	}

	var userID int64
	err = testPool.QueryRow(ctx,
		`INSERT INTO users (name, email) VALUES ('Test User', 'test@example.com') RETURNING id`).Scan(&userID)
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}

	users := repository.NewUserRepository(testPool)
	products := repository.NewProductRepository(testPool)
	orders := repository.NewOrderRepository(testPool)

	return &fixture{
		ctx:      ctx,
		orders:   service.NewOrderService(testPool, users, products, orders),
		products: service.NewProductService(products),
		userID:   userID,
	}
}

func (f *fixture) createProduct(t *testing.T, sku string, price int64, stock int) int64 {
	t.Helper()
	var id int64
	err := testPool.QueryRow(f.ctx,
		`INSERT INTO products (sku, name, price, stock) VALUES ($1, $1, $2, $3) RETURNING id`,
		sku, price, stock).Scan(&id)
	if err != nil {
		t.Fatalf("insert product: %v", err)
	}
	return id
}

func (f *fixture) stock(t *testing.T, productID int64) int {
	t.Helper()
	var stock int
	if err := testPool.QueryRow(f.ctx, `SELECT stock FROM products WHERE id = $1`, productID).Scan(&stock); err != nil {
		t.Fatalf("read stock: %v", err)
	}
	return stock
}

func (f *fixture) countOrders(t *testing.T) int {
	t.Helper()
	var n int
	if err := testPool.QueryRow(f.ctx, `SELECT count(*) FROM orders`).Scan(&n); err != nil {
		t.Fatalf("count orders: %v", err)
	}
	return n
}

func line(productID int64, qty int) service.OrderLineInput {
	return service.OrderLineInput{ProductID: productID, Quantity: qty}
}

func (f *fixture) order(lines ...service.OrderLineInput) service.CreateOrderInput {
	return service.CreateOrderInput{UserID: f.userID, Items: lines}
}
