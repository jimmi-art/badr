package domain

import (
	"context"
	"fmt"

	"badr/internal/modules/users/domain/entities"
	"badr/internal/modules/users/domain/outports"
)

type Service struct {
	users outports.UsersRepository
}

func NewService(users outports.UsersRepository) *Service {
	return &Service{users: users}
}

func (s *Service) ListUsers(ctx context.Context) ([]entities.User, error) {
	users, err := s.users.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	return users, nil
}
