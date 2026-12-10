package http_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"order-stock-app/backend/internal/domain"
	apihttp "order-stock-app/backend/internal/http"
	"order-stock-app/backend/internal/http/handler"
	"order-stock-app/backend/internal/service"
)

// These tests exercise routing, request validation and error mapping without
// a database: services are replaced by fakes.

type fakePinger struct{}

func (fakePinger) Ping(context.Context) error { return nil }

type fakeUsers struct{}

func (fakeUsers) List(context.Context) ([]domain.User, error) { return []domain.User{{ID: 1}}, nil }

type fakeProducts struct{ err error }

func (f fakeProducts) List(context.Context) ([]domain.Product, error) { return nil, f.err }
func (f fakeProducts) Get(context.Context, int64) (domain.Product, error) {
	return domain.Product{}, f.err
}
func (f fakeProducts) Create(context.Context, service.CreateProductInput) (domain.Product, error) {
	return domain.Product{ID: 1}, f.err
}
func (f fakeProducts) Update(context.Context, int64, service.UpdateProductInput) (domain.Product, error) {
	return domain.Product{}, f.err
}
func (f fakeProducts) Restock(context.Context, int64, int) (domain.Product, error) {
	return domain.Product{}, f.err
}

type fakeOrders struct {
	err       error
	gotCreate *service.CreateOrderInput
}

func (f *fakeOrders) Create(_ context.Context, in service.CreateOrderInput) (domain.OrderResult, error) {
	f.gotCreate = &in
	return domain.OrderResult{}, f.err
}
func (f *fakeOrders) Cancel(context.Context, int64) (domain.OrderResult, error) {
	return domain.OrderResult{}, f.err
}
func (f *fakeOrders) Get(context.Context, int64) (domain.Order, error) { return domain.Order{}, f.err }
func (f *fakeOrders) List(context.Context, service.ListOrdersInput) ([]domain.Order, error) {
	return nil, f.err
}

type errorEnvelope struct {
	Error struct {
		Code    string          `json:"code"`
		Message string          `json:"message"`
		Details json.RawMessage `json:"details"`
	} `json:"error"`
}

func newRouter(products handler.ProductService, orders handler.OrderService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	return apihttp.NewRouter(apihttp.Handlers{
		Health:  handler.NewHealthHandler(fakePinger{}),
		User:    handler.NewUserHandler(fakeUsers{}),
		Product: handler.NewProductHandler(products),
		Order:   handler.NewOrderHandler(orders),
	}, []string{"http://localhost:5173"})
}

func do(r http.Handler, method, path, body string) *httptest.ResponseRecorder {
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func decodeError(t *testing.T, w *httptest.ResponseRecorder) errorEnvelope {
	t.Helper()
	var env errorEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("response is not an error envelope: %v (%s)", err, w.Body.String())
	}
	return env
}

func TestValidationErrors(t *testing.T) {
	tests := []struct {
		name, method, path, body string
		wantDetail               string // substring expected in the body
	}{
		{"order without body", "POST", "/api/v1/orders", "", "Request body is required"},
		{"order with no items", "POST", "/api/v1/orders", `{"user_id":1,"items":[]}`, `"field":"items"`},
		{"order with zero quantity", "POST", "/api/v1/orders", `{"user_id":1,"items":[{"product_id":1,"quantity":0}]}`, `"field":"items[0].quantity"`},
		{"order missing user", "POST", "/api/v1/orders", `{"items":[{"product_id":1,"quantity":1}]}`, `"field":"user_id"`},
		{"order with unknown field", "POST", "/api/v1/orders", `{"user_id":1,"items":[{"product_id":1,"qty":1}]}`, `unknown field`},
		{"order with malformed json", "POST", "/api/v1/orders", `{"user_id":`, "not valid JSON"},
		{"order with wrong type", "POST", "/api/v1/orders", `{"user_id":"one","items":[]}`, "must be an integer"},
		{"non-numeric order id", "GET", "/api/v1/orders/abc", "", "Invalid id"},
		{"bad status filter", "GET", "/api/v1/orders?status=PENDING", "", `"field":"status"`},
		{"product missing fields", "POST", "/api/v1/products", `{"sku":"X"}`, `"field":"price"`},
		{"product negative stock", "POST", "/api/v1/products", `{"sku":"X","name":"x","price":1,"stock":-1}`, `"field":"stock"`},
		{"restock zero", "POST", "/api/v1/products/1/restock", `{"quantity":0}`, `"field":"quantity"`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRouter(fakeProducts{}, &fakeOrders{})
			w := do(r, tc.method, tc.path, tc.body)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (%s)", w.Code, w.Body.String())
			}
			if env := decodeError(t, w); env.Error.Code != "VALIDATION_ERROR" {
				t.Errorf("code = %q, want VALIDATION_ERROR", env.Error.Code)
			}
			if !strings.Contains(w.Body.String(), tc.wantDetail) {
				t.Errorf("body %s does not contain %q", w.Body.String(), tc.wantDetail)
			}
		})
	}
}

func TestDomainErrorMapping(t *testing.T) {
	shortage := domain.NewInsufficientStockError([]domain.StockShortage{
		{ProductID: 5, ProductName: "Cable", Requested: 5, Available: 2},
	})

	tests := []struct {
		name       string
		err        error
		method     string
		path, body string
		wantStatus int
		wantCode   string
	}{
		{"insufficient stock", shortage, "POST", "/api/v1/orders", `{"user_id":1,"items":[{"product_id":5,"quantity":5}]}`, 409, "INSUFFICIENT_STOCK"},
		{"already cancelled", domain.ErrOrderAlreadyCancelled, "POST", "/api/v1/orders/1/cancel", "", 409, "ORDER_ALREADY_CANCELLED"},
		{"order not found", domain.ErrOrderNotFound, "GET", "/api/v1/orders/1", "", 404, "ORDER_NOT_FOUND"},
		{"user not found", domain.ErrUserNotFound, "POST", "/api/v1/orders", `{"user_id":9,"items":[{"product_id":1,"quantity":1}]}`, 404, "USER_NOT_FOUND"},
		{"unexpected error is hidden", errors.New("pq: connection refused at 10.0.0.1"), "GET", "/api/v1/orders", "", 500, "INTERNAL_ERROR"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRouter(fakeProducts{}, &fakeOrders{err: tc.err})
			w := do(r, tc.method, tc.path, tc.body)

			if w.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d (%s)", w.Code, tc.wantStatus, w.Body.String())
			}
			env := decodeError(t, w)
			if env.Error.Code != tc.wantCode {
				t.Errorf("code = %q, want %q", env.Error.Code, tc.wantCode)
			}
			if strings.Contains(w.Body.String(), "10.0.0.1") {
				t.Errorf("internal error details leaked: %s", w.Body.String())
			}
		})
	}

	t.Run("insufficient stock exposes shortage details", func(t *testing.T) {
		r := newRouter(fakeProducts{}, &fakeOrders{err: shortage})
		w := do(r, "POST", "/api/v1/orders", `{"user_id":1,"items":[{"product_id":5,"quantity":5}]}`)
		var details []domain.StockShortage
		if err := json.Unmarshal(decodeError(t, w).Error.Details, &details); err != nil {
			t.Fatalf("decode details: %v", err)
		}
		if len(details) != 1 || details[0].Available != 2 || details[0].Requested != 5 {
			t.Errorf("details = %+v", details)
		}
	})

	t.Run("product sku conflict", func(t *testing.T) {
		r := newRouter(fakeProducts{err: domain.ErrSKUAlreadyExists}, &fakeOrders{})
		w := do(r, "POST", "/api/v1/products", `{"sku":"KB-001","name":"x","price":1,"stock":1}`)
		if w.Code != http.StatusConflict || decodeError(t, w).Error.Code != "SKU_ALREADY_EXISTS" {
			t.Errorf("got %d %s", w.Code, w.Body.String())
		}
	})
}

func TestCreateOrder_PassesRequestToService(t *testing.T) {
	orders := &fakeOrders{}
	r := newRouter(fakeProducts{}, orders)

	w := do(r, "POST", "/api/v1/orders", `{"user_id":2,"items":[{"product_id":3,"quantity":4}]}`)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (%s)", w.Code, w.Body.String())
	}
	got := orders.gotCreate
	if got == nil || got.UserID != 2 || len(got.Items) != 1 || got.Items[0].ProductID != 3 || got.Items[0].Quantity != 4 {
		t.Errorf("service received %+v", got)
	}
}

func TestUnknownRoute(t *testing.T) {
	w := do(newRouter(fakeProducts{}, &fakeOrders{}), "GET", "/api/v1/nope", "")
	if w.Code != http.StatusNotFound || decodeError(t, w).Error.Code != "ROUTE_NOT_FOUND" {
		t.Errorf("got %d %s", w.Code, w.Body.String())
	}
}

func TestCORS(t *testing.T) {
	r := newRouter(fakeProducts{}, &fakeOrders{})

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/orders", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Errorf("allowed origin header = %q", got)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	req.Header.Set("Origin", "http://evil.example")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("unexpected CORS header for foreign origin: %q", got)
	}
}
