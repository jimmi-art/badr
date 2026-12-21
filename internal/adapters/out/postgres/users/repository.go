package users

import (
	"context"

	"gorm.io/gorm"

	"badr/internal/modules/users/domain/entities"
)

type Repository struct {
	DB *gorm.DB
}

func NewRepo(db *gorm.DB) Repository {
	return Repository{DB: db}
}

func (r Repository) ListUsers(ctx context.Context) ([]entities.User, error) {
	var records []userRecord
	if err := r.DB.WithContext(ctx).Order("id").Find(&records).Error; err != nil {
		return nil, err
	}

	users := make([]entities.User, 0, len(records))
	for _, record := range records {
		users = append(users, entities.User{ID: record.ID, Name: record.Name})
	}
	return users, nil
}
