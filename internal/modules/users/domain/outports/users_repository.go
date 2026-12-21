package outports

import (
	"context"

	"badr/internal/modules/users/domain/entities"
)

type UsersRepository interface {
	ListUsers(ctx context.Context) ([]entities.User, error)
}
