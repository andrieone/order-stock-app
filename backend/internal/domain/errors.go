package domain

import "fmt"

// ErrorKind classifies business errors so the HTTP layer can map them to
// status codes without knowing about individual error cases.
type ErrorKind int

const (
	KindValidation ErrorKind = iota + 1
	KindNotFound
	KindConflict
)

// Error is a business error with a stable machine-readable Code that the
// frontend can rely on, a human-readable Message and optional Details.
type Error struct {
	Kind    ErrorKind
	Code    string
	Message string
	Details any
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// Is makes errors.Is match on Code, so an error carrying Details still
// matches its sentinel (e.g. errors.Is(err, ErrInsufficientStock)).
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && t.Code == e.Code
}

func NewValidationError(message string, details any) *Error {
	return &Error{Kind: KindValidation, Code: "VALIDATION_ERROR", Message: message, Details: details}
}

// FieldError describes one invalid input field.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

var (
	ErrUserNotFound          = &Error{Kind: KindNotFound, Code: "USER_NOT_FOUND", Message: "User not found"}
	ErrProductNotFound       = &Error{Kind: KindNotFound, Code: "PRODUCT_NOT_FOUND", Message: "Product not found"}
	ErrSKUAlreadyExists      = &Error{Kind: KindConflict, Code: "SKU_ALREADY_EXISTS", Message: "A product with this SKU already exists"}
	ErrOrderNotFound         = &Error{Kind: KindNotFound, Code: "ORDER_NOT_FOUND", Message: "Order not found"}
	ErrOrderAlreadyCancelled = &Error{Kind: KindConflict, Code: "ORDER_ALREADY_CANCELLED", Message: "Order has already been cancelled"}
	ErrInsufficientStock     = &Error{Kind: KindConflict, Code: "INSUFFICIENT_STOCK", Message: "Insufficient stock"}
)

// StockShortage describes one order line that cannot be fulfilled.
type StockShortage struct {
	ProductID   int64  `json:"product_id"`
	ProductName string `json:"product_name"`
	Requested   int    `json:"requested"`
	Available   int    `json:"available"`
}

func NewInsufficientStockError(shortages []StockShortage) *Error {
	msg := "Insufficient stock for " + shortages[0].ProductName
	if len(shortages) > 1 {
		msg = fmt.Sprintf("Insufficient stock for %d products", len(shortages))
	}
	return &Error{Kind: KindConflict, Code: ErrInsufficientStock.Code, Message: msg, Details: shortages}
}

func NewProductsNotFoundError(ids []int64) *Error {
	return &Error{
		Kind:    KindNotFound,
		Code:    ErrProductNotFound.Code,
		Message: "One or more products were not found",
		Details: map[string]any{"product_ids": ids},
	}
}
