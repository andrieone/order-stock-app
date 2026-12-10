// Package service holds business rules and owns transaction boundaries.
package service

import (
	"context"

	"order-stock-app/backend/internal/domain"
	"order-stock-app/backend/internal/repository"
)

type UserService struct {
	users *repository.UserRepository
}

func NewUserService(users *repository.UserRepository) *UserService {
	return &UserService{users: users}
}

func (s *UserService) List(ctx context.Context) ([]domain.User, error) {
	return s.users.List(ctx)
}
