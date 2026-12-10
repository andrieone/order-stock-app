package handler

import (
	"context"

	"github.com/gin-gonic/gin"

	"order-stock-app/backend/internal/domain"
	"order-stock-app/backend/internal/http/response"
)

type UserService interface {
	List(ctx context.Context) ([]domain.User, error)
}

type UserHandler struct {
	users UserService
}

func NewUserHandler(users UserService) *UserHandler { return &UserHandler{users: users} }

// List handles GET /users.
func (h *UserHandler) List(c *gin.Context) {
	users, err := h.users.List(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	response.OK(c, users)
}
