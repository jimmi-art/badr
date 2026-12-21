package boot

import (
	"gorm.io/gorm"

	usersrepo "badr/internal/adapters/out/postgres/users"
	"badr/internal/modules/users/domain"
	"badr/internal/modules/users/usecases"
)

// ListUsersBoot wires the list-users use case to its Postgres repository.
func ListUsersBoot(db *gorm.DB) *usecases.ListUsersUsecase {
	repo := usersrepo.NewRepo(db)
	svc := domain.NewService(repo)
	return usecases.NewListUsersUsecase(svc)
}
