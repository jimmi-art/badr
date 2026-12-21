package domain

import (
	"context"
	"fmt"
	"log/slog"

	"badr/internal/modules/users/domain/entities"
	"badr/internal/modules/users/domain/outports"
)

type Service struct {
	users     outports.UsersRepository
	nicknames outports.NicknameProvider
}

func NewService(users outports.UsersRepository, nicknames outports.NicknameProvider) *Service {
	return &Service{users: users, nicknames: nicknames}
}

// ListUsers returns the users with a random nickname each. If nicknames cannot
// be obtained, users are still returned without one.
func (s *Service) ListUsers(ctx context.Context) ([]entities.User, error) {
	users, err := s.users.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	if len(users) == 0 {
		return users, nil
	}

	nicknames, err := s.nicknames.RandomNicknames(ctx, len(users))
	if err != nil || len(nicknames) != len(users) {
		slog.WarnContext(ctx, "nicknames unavailable, returning users without them", "error", err)
		return users, nil
	}
	for i := range users {
		users[i].Nickname = nicknames[i]
	}
	return users, nil
}
