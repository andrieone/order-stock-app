package service

import (
	"context"
	"strings"

	"order-stock-app/backend/internal/domain"
	"order-stock-app/backend/internal/repository"
)

type ProductService struct {
	products *repository.ProductRepository
}

func NewProductService(products *repository.ProductRepository) *ProductService {
	return &ProductService{products: products}
}

type CreateProductInput struct {
	SKU   string
	Name  string
	Price int64
	Stock int
}

// UpdateProductInput: nil fields are left unchanged. Stock is an absolute
// value (manual correction); use Restock to add stock safely.
type UpdateProductInput struct {
	Name  *string
	Price *int64
	Stock *int
}

func (s *ProductService) List(ctx context.Context) ([]domain.Product, error) {
	return s.products.List(ctx)
}

func (s *ProductService) Get(ctx context.Context, id int64) (domain.Product, error) {
	return s.products.GetByID(ctx, id)
}

func (s *ProductService) Create(ctx context.Context, in CreateProductInput) (domain.Product, error) {
	sku := strings.ToUpper(strings.TrimSpace(in.SKU))
	name := strings.TrimSpace(in.Name)

	var fieldErrs []domain.FieldError
	if sku == "" {
		fieldErrs = append(fieldErrs, domain.FieldError{Field: "sku", Message: "is required"})
	}
	if name == "" {
		fieldErrs = append(fieldErrs, domain.FieldError{Field: "name", Message: "is required"})
	}
	if len(fieldErrs) > 0 {
		return domain.Product{}, domain.NewValidationError("Request validation failed", fieldErrs)
	}

	return s.products.Create(ctx, repository.CreateProductParams{
		SKU: sku, Name: name, Price: in.Price, Stock: in.Stock,
	})
}

func (s *ProductService) Update(ctx context.Context, id int64, in UpdateProductInput) (domain.Product, error) {
	if in.Name == nil && in.Price == nil && in.Stock == nil {
		return domain.Product{}, domain.NewValidationError("Provide at least one of: name, price, stock", nil)
	}
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" {
			return domain.Product{}, domain.NewValidationError("Request validation failed",
				[]domain.FieldError{{Field: "name", Message: "must not be empty"}})
		}
		in.Name = &name
	}

	return s.products.Update(ctx, id, repository.UpdateProductParams{
		Name: in.Name, Price: in.Price, Stock: in.Stock,
	})
}

// Restock adds quantity to the current stock atomically.
func (s *ProductService) Restock(ctx context.Context, id int64, quantity int) (domain.Product, error) {
	if quantity <= 0 {
		return domain.Product{}, domain.NewValidationError("Request validation failed",
			[]domain.FieldError{{Field: "quantity", Message: "must be greater than 0"}})
	}
	return s.products.AddStock(ctx, id, quantity)
}
