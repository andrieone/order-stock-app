package handler

import (
	"context"

	"github.com/gin-gonic/gin"

	"order-stock-app/backend/internal/domain"
	"order-stock-app/backend/internal/http/response"
	"order-stock-app/backend/internal/service"
)

type ProductService interface {
	List(ctx context.Context) ([]domain.Product, error)
	Get(ctx context.Context, id int64) (domain.Product, error)
	Create(ctx context.Context, in service.CreateProductInput) (domain.Product, error)
	Update(ctx context.Context, id int64, in service.UpdateProductInput) (domain.Product, error)
	Restock(ctx context.Context, id int64, quantity int) (domain.Product, error)
}

type ProductHandler struct {
	products ProductService
}

func NewProductHandler(products ProductService) *ProductHandler {
	return &ProductHandler{products: products}
}

// Upper bounds keep values sane and well inside INTEGER/BIGINT ranges.
type createProductRequest struct {
	SKU   string `json:"sku" binding:"required,max=50"`
	Name  string `json:"name" binding:"required,max=200"`
	Price *int64 `json:"price" binding:"required,min=0,max=1000000000000"`
	Stock *int   `json:"stock" binding:"required,min=0,max=1000000"`
}

// Pointers distinguish "field omitted" (unchanged) from an explicit 0.
type updateProductRequest struct {
	Name  *string `json:"name" binding:"omitempty,max=200"`
	Price *int64  `json:"price" binding:"omitempty,min=0,max=1000000000000"`
	Stock *int    `json:"stock" binding:"omitempty,min=0,max=1000000"`
}

type restockRequest struct {
	Quantity int `json:"quantity" binding:"min=1,max=1000000"`
}

// List handles GET /products.
func (h *ProductHandler) List(c *gin.Context) {
	products, err := h.products.List(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, products)
}

// Get handles GET /products/:id.
func (h *ProductHandler) Get(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	product, err := h.products.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, product)
}

// Create handles POST /products.
func (h *ProductHandler) Create(c *gin.Context) {
	var req createProductRequest
	if !bindJSON(c, &req) {
		return
	}
	product, err := h.products.Create(c.Request.Context(), service.CreateProductInput{
		SKU: req.SKU, Name: req.Name, Price: *req.Price, Stock: *req.Stock,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	response.Created(c, product)
}

// Update handles PATCH /products/:id.
func (h *ProductHandler) Update(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req updateProductRequest
	if !bindJSON(c, &req) {
		return
	}
	product, err := h.products.Update(c.Request.Context(), id, service.UpdateProductInput{
		Name: req.Name, Price: req.Price, Stock: req.Stock,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, product)
}

// Restock handles POST /products/:id/restock.
func (h *ProductHandler) Restock(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	var req restockRequest
	if !bindJSON(c, &req) {
		return
	}
	product, err := h.products.Restock(c.Request.Context(), id, req.Quantity)
	if err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, product)
}
