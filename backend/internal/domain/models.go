// Package domain holds the core entities and business errors. It has no
// dependencies on HTTP or the database.
package domain

import "time"

type User struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

// Product prices are integers in the smallest currency unit (IDR).
type Product struct {
	ID        int64     `json:"id"`
	SKU       string    `json:"sku"`
	Name      string    `json:"name"`
	Price     int64     `json:"price"`
	Stock     int       `json:"stock"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type OrderStatus string

const (
	OrderStatusCompleted OrderStatus = "COMPLETED"
	OrderStatusCancelled OrderStatus = "CANCELLED"
)

type Order struct {
	ID          int64       `json:"id"`
	UserID      int64       `json:"user_id"`
	UserName    string      `json:"user_name"`
	Status      OrderStatus `json:"status"`
	TotalItems  int         `json:"total_items"`
	TotalAmount int64       `json:"total_amount"`
	CreatedAt   time.Time   `json:"created_at"`
	CancelledAt *time.Time  `json:"cancelled_at"`
	// Items is only loaded for single-order reads (omitted in list responses).
	Items []OrderItem `json:"items,omitempty"`
}

// OrderItem keeps a snapshot of the product name and price at order time.
type OrderItem struct {
	ID          int64  `json:"id"`
	ProductID   int64  `json:"product_id"`
	ProductName string `json:"product_name"`
	UnitPrice   int64  `json:"unit_price"`
	Quantity    int    `json:"quantity"`
	Subtotal    int64  `json:"subtotal"`
}

// OrderResult is returned by state-changing order operations: the order plus
// the current state of every product whose stock changed, so clients can
// update their stock display without another request.
type OrderResult struct {
	Order    Order     `json:"order"`
	Products []Product `json:"products"`
}
