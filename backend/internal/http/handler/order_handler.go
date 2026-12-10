package handler

import (
	"context"

	"github.com/gin-gonic/gin"

	"order-stock-app/backend/internal/domain"
	"order-stock-app/backend/internal/http/response"
	"order-stock-app/backend/internal/service"
)

type OrderService interface {
	Create(ctx context.Context, in service.CreateOrderInput) (domain.OrderResult, error)
}

type OrderHandler struct {
	orders OrderService
}

func NewOrderHandler(orders OrderService) *OrderHandler { return &OrderHandler{orders: orders} }

type createOrderRequest struct {
	UserID int64              `json:"user_id" binding:"required,gt=0"`
	Items  []orderItemRequest `json:"items" binding:"required,min=1,max=50,dive"`
}

type orderItemRequest struct {
	ProductID int64 `json:"product_id" binding:"required,gt=0"`
	Quantity  int   `json:"quantity" binding:"min=1,max=10000"`
}

// Create handles POST /orders.
func (h *OrderHandler) Create(c *gin.Context) {
	var req createOrderRequest
	if !bindJSON(c, &req) {
		return
	}
	in := service.CreateOrderInput{UserID: req.UserID, Items: make([]service.OrderLineInput, len(req.Items))}
	for i, it := range req.Items {
		in.Items[i] = service.OrderLineInput{ProductID: it.ProductID, Quantity: it.Quantity}
	}

	result, err := h.orders.Create(c.Request.Context(), in)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Created(c, result)
}
