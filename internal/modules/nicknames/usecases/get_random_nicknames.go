package usecases

import (
	"context"

	"badr/internal/modules/nicknames/domain"
	"badr/internal/modules/nicknames/domain/entities"
)

type GetRandomNicknamesUsecase struct {
	service domain.NicknamesService
}

func NewGetRandomNicknamesUsecase(service domain.NicknamesService) *GetRandomNicknamesUsecase {
	return &GetRandomNicknamesUsecase{service: service}
}

func (u *GetRandomNicknamesUsecase) Execute(ctx context.Context, count int) ([]entities.Nickname, error) {
	return u.service.RandomNicknames(ctx, count)
}
