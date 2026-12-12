package user

import "context"

type Service interface {
	RegisterUser(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id uint64) (*User, error)
}

type service struct {
	repository Repository
}

func NewService(r Repository) Service {
	return &service{repository: r}
}

func (s *service) RegisterUser(ctx context.Context, user *User) error {
	return s.repository.RegisterUser(ctx, user)
}

func (s *service) GetByID(ctx context.Context, id uint64) (*User, error) {
	return s.repository.GetByID(ctx, id)
}
