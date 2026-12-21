package usecases

import (
	"context"

	"badr/internal/modules/users/domain"
	"badr/internal/modules/users/domain/entities"
)

type ListUsersUsecase struct {
	service domain.UsersService
}

func NewListUsersUsecase(service domain.UsersService) *ListUsersUsecase {
	return &ListUsersUsecase{service: service}
}

func (u *ListUsersUsecase) Execute(ctx context.Context) ([]entities.User, error) {
	return u.service.ListUsers(ctx)
}
