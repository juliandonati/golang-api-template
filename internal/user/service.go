package user

import (
	"context"
	"errors"

	"github.com/golang-api-template/internal/errorx"
	"gorm.io/gorm"
)

type Repository interface {
	GetByID(ctx context.Context, id uint64) (*User, error)
	SaveUser(ctx context.Context, user *User) error
}

type service struct {
	repository Repository
}

func NewService(r Repository) *service {
	return &service{repository: r}
}

func (s *service) getPublicInfoByID(ctx context.Context, id uint64) (*User, error) {
	user, err := s.repository.GetByID(ctx, id)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errorx.NewResourceNotFoundError("Usuario no encontrado")
		}
		return nil, errorx.InternalError
	}
	return user, nil
}
