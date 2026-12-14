package user

import (
	"context"

	"gorm.io/gorm"
)

type Repository interface {
	registerUser(ctx context.Context, user *User) error
	getByID(ctx context.Context, id uint64) (*User, error)
	existsByUsername(ctx context.Context, username string) (bool, error)
	existsByEmail(ctx context.Context, email string) (bool, error)
	getByUsername(ctx context.Context, username string) (*User, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(newDB *gorm.DB) Repository {
	return &repository{db: newDB}
}

func (r *repository) registerUser(ctx context.Context, user *User) error {
	return gorm.G[User](r.db).Create(ctx, user)
}

func (r *repository) getByID(ctx context.Context, id uint64) (*User, error) {
	user, err := gorm.G[User](r.db).Where("id = ?", id).First(ctx)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *repository) getByUsername(ctx context.Context, username string) (*User, error) {
	user, err := gorm.G[User](r.db).Where("username = ?", username).First(ctx)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *repository) existsByUsername(ctx context.Context, username string) (bool, error) {
	var exists bool
	err := r.db.Raw("SELECT EXISTS(SELECT 1 FROM users WHERE username = ?)", username).Scan(&exists).Error

	return exists, err
}

func (r *repository) existsByEmail(ctx context.Context, email string) (bool, error) {
	var exists bool
	err := r.db.Raw("SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)", email).Scan(&exists).Error

	return exists, err
}
