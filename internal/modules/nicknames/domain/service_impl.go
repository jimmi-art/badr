package domain

import (
	"context"
	"errors"
	"fmt"

	"badr/internal/modules/nicknames/domain/entities"
	"badr/internal/modules/nicknames/domain/outports"
)

var ErrNoNicknames = errors.New("no nicknames available")

type Service struct {
	nicknames outports.NicknamesRepository
	intn      func(n int) int // injected random source, returns a value in [0, n)
}

func NewService(nicknames outports.NicknamesRepository, intn func(n int) int) *Service {
	return &Service{nicknames: nicknames, intn: intn}
}

func (s *Service) RandomNicknames(ctx context.Context, count int) ([]entities.Nickname, error) {
	if count <= 0 {
		return nil, nil
	}

	all, err := s.nicknames.ListNicknames(ctx)
	if err != nil {
		return nil, fmt.Errorf("list nicknames: %w", err)
	}
	if len(all) == 0 {
		return nil, ErrNoNicknames
	}

	picked := make([]entities.Nickname, count)
	for i := range picked {
		picked[i] = all[s.intn(len(all))]
	}
	return picked, nil
}
