package domain

import (
	"context"

	"badr/internal/modules/nicknames/domain/entities"
)

type NicknamesService interface {
	// RandomNicknames returns count nicknames picked at random; repeats are allowed.
	RandomNicknames(ctx context.Context, count int) ([]entities.Nickname, error)
}
