package user

import (
	"context"

	"gorm.io/gorm"
)

type Repository interface {
	GetByID(ctx context.Context, id uint64) (*User, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(newDB *gorm.DB) Repository {
	return &repository{db: newDB}
}

func (r *repository) GetByID(ctx context.Context, id uint64) (*User, error) {
	user, err := gorm.G[User](r.db).Where("id = ?", id).First(ctx)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
