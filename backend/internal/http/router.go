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
	Health *handler.HealthHandler
	User   *handler.UserHandler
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

	return r
}
