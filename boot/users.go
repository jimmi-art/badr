package boot

import (
	"gorm.io/gorm"

	"badr/internal/adapters/out/nicknamesclient"
	usersrepo "badr/internal/adapters/out/postgres/users"
	"badr/internal/modules/users/domain"
	"badr/internal/modules/users/usecases"
)

// ListUsersBoot wires the list-users use case to its repository and to the nicknames module.
func ListUsersBoot(db *gorm.DB) *usecases.ListUsersUsecase {
	repo := usersrepo.NewRepo(db)
	nicknames := nicknamesclient.NewClient(NicknamesBoot(db))
	svc := domain.NewService(repo, nicknames)
	return usecases.NewListUsersUsecase(svc)
}
