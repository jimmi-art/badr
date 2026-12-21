package outports

import (
	"context"

	"badr/internal/modules/nicknames/domain/entities"
)

type NicknamesRepository interface {
	ListNicknames(ctx context.Context) ([]entities.Nickname, error)
}
