package user

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

func NewRepository(newDB *gorm.DB) *repository {
	return &repository{db: newDB}
}

func (r *repository) SaveUser(ctx context.Context, user *User) error {
	return gorm.G[User](r.db).Create(ctx, user)
}

func (r *repository) UpdatePassword(ctx context.Context, id uint64, newPassword string) error {
	return r.update(ctx, id, "password", newPassword)
}

func (r *repository) UpdateUsername(ctx context.Context, id uint64, newUsername string) error {
	return r.update(ctx, id, "username", newUsername)
}

func (r *repository) UpdateEmail(ctx context.Context, id uint64, newEmail string) error {
	return r.update(ctx, id, "email", newEmail)
}

func (r *repository) UpdateRole(ctx context.Context, id uint64, newRole string) error {
	return r.update(ctx, id, "role", newRole)
}

func (r *repository) DeactivateUser(ctx context.Context, id uint64) error {
	return r.update(ctx, id, "state", "INACTIVE")
}

func (r *repository) ReactivateUser(ctx context.Context, id uint64) error {
	return r.update(ctx, id, "state", "ACTIVE")
}

func (r *repository) BanUser(ctx context.Context, id uint64) error {
	return r.update(ctx, id, "state", "BANNED")
}

func (r *repository) update(ctx context.Context, id uint64, fieldName string, fieldValue any) error {
	queryStr := fmt.Sprintf(`UPDATE users SET %s = '%v', updated_at = NOW() WHERE id = %d`, fieldName, fieldValue, id)
	result := r.db.WithContext(ctx).Exec(queryStr)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *repository) DeleteByID(ctx context.Context, id uint64) error {
	_, err := gorm.G[User](r.db).Where("id = ?", id).Delete(ctx)
	return err
}

func (r *repository) GetByID(ctx context.Context, id uint64) (*User, error) {
	user, err := gorm.G[User](r.db).Where("id = ?", id).First(ctx)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *repository) GetByUsername(ctx context.Context, username string) (*User, error) {
	user, err := gorm.G[User](r.db).Where("username = ?", username).First(ctx)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *repository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	var exists bool
	err := r.db.WithContext(ctx).Raw("SELECT EXISTS(SELECT 1 FROM users WHERE username = ?)", username).Scan(&exists).Error

	return exists, err
}

func (r *repository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var exists bool
	err := r.db.WithContext(ctx).Raw("SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)", email).Scan(&exists).Error

	return exists, err
}
