package user

import (
	"context"
	"net/http"

	"github.com/golang-api-template/internal/errorx"
	"github.com/golang-api-template/internal/securityx"
)

type Service interface {
	registerUser(ctx context.Context, user *User) error
	getByID(ctx context.Context, id uint64) (*User, error)
}

type service struct {
	repository Repository
}

func NewService(r Repository) Service {
	return &service{repository: r}
}

func (s *service) registerUser(ctx context.Context, user *User) error {
	existsByEmail, errEBE := s.repository.existsByEmail(ctx, user.Email)
	if errEBE != nil {
		return errorx.InternalError
	}
	if existsByEmail {
		return errorx.NewAppError(http.StatusConflict, "El email ingresado ya se encuentra en uso")
	}

	existsByUsername, errEBU := s.repository.existsByUsername(ctx, user.Username)
	if errEBU != nil {
		return errorx.InternalError
	}
	if existsByUsername {
		return errorx.NewAppError(http.StatusConflict, "El nombre de usuario ingresado ya se encuentra en uso")
	}

	// Hasheo de contraseña
	hashedPassword, errHash := securityx.HashPassword(user.Password)
	if errHash != nil {
		return errorx.InternalError
	}
	user.Password = string(hashedPassword)

	if err := s.repository.registerUser(ctx, user); err != nil {
		return errorx.InternalError
	}

	return nil
}
func (s *service) getByID(ctx context.Context, id uint64) (*User, error) {
	return s.repository.getByID(ctx, id)
}
