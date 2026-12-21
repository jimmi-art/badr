package nicknames

import (
	"context"

	"gorm.io/gorm"

	"badr/internal/modules/nicknames/domain/entities"
)

type Repository struct {
	DB *gorm.DB
}

func NewRepo(db *gorm.DB) Repository {
	return Repository{DB: db}
}

func (r Repository) ListNicknames(ctx context.Context) ([]entities.Nickname, error) {
	var records []nicknameRecord
	if err := r.DB.WithContext(ctx).Order("id").Find(&records).Error; err != nil {
		return nil, err
	}

	nicknames := make([]entities.Nickname, 0, len(records))
	for _, record := range records {
		nicknames = append(nicknames, entities.Nickname{ID: record.ID, Value: record.Nickname})
	}
	return nicknames, nil
}
