// Package http wires routes, middleware and handlers together.
package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"order-stock-app/backend/internal/http/handler"
	"order-stock-app/backend/internal/http/middleware"
	"order-stock-app/backend/internal/http/response"
)

type Handlers struct {
	Health  *handler.HealthHandler
	User    *handler.UserHandler
	Product *handler.ProductHandler
	Order   *handler.OrderHandler
}

func NewRouter(h Handlers, corsOrigins []string) *gin.Engine {
	handler.ConfigureValidation()

	r := gin.New()
	r.Use(middleware.Recovery(), middleware.RequestLogger(), middleware.CORS(corsOrigins))

	r.NoRoute(func(c *gin.Context) {
		response.Error(c, http.StatusNotFound, "ROUTE_NOT_FOUND", "Route not found", nil)
	})

	api := r.Group("/api/v1")
	api.GET("/health", h.Health.Check)

	api.GET("/users", h.User.List)

	products := api.Group("/products")
	products.GET("", h.Product.List)
	products.POST("", h.Product.Create)
	products.GET("/:id", h.Product.Get)
	products.PATCH("/:id", h.Product.Update)
	products.POST("/:id/restock", h.Product.Restock)

	orders := api.Group("/orders")
	orders.GET("", h.Order.List)
	orders.POST("", h.Order.Create)
	orders.GET("/:id", h.Order.Get)
	orders.POST("/:id/cancel", h.Order.Cancel)

	return r
}
