package boot

import (
	"math/rand/v2"

	"gorm.io/gorm"

	nicknamesrepo "badr/internal/adapters/out/postgres/nicknames"
	"badr/internal/modules/nicknames/domain"
	"badr/internal/modules/nicknames/usecases"
)

// NicknamesBoot wires the nicknames use case to its Postgres repository.
func NicknamesBoot(db *gorm.DB) *usecases.GetRandomNicknamesUsecase {
	repo := nicknamesrepo.NewRepo(db)
	svc := domain.NewService(repo, rand.IntN)
	return usecases.NewGetRandomNicknamesUsecase(svc)
}
