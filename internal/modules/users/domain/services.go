package domain

import (
	"context"

	"badr/internal/modules/users/domain/entities"
)

type UsersService interface {
	ListUsers(ctx context.Context) ([]entities.User, error)
}
