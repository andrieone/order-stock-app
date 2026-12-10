package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"order-stock-app/backend/internal/http/response"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type HealthHandler struct {
	db Pinger
}

func NewHealthHandler(db Pinger) *HealthHandler { return &HealthHandler{db: db} }

// Check reports whether the API and its database are reachable.
func (h *HealthHandler) Check(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := h.db.Ping(ctx); err != nil {
		response.Error(c, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Database is not reachable", nil)
		return
	}
	response.OK(c, gin.H{"status": "ok"})
}
