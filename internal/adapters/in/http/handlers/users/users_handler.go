package users

import (
	"context"

	"badr/internal/modules/users/domain/entities"
)

// UsersLister is the use case the handler needs, defined by its consumer.
type UsersLister interface {
	Execute(ctx context.Context) ([]entities.User, error)
}

type Handler struct {
	listUsersUsecase UsersLister
}

func NewUsersHandler(listUsersUsecase UsersLister) *Handler {
	return &Handler{listUsersUsecase: listUsersUsecase}
}
