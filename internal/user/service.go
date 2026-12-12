package user

import "context"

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
	return s.repository.registerUser(ctx, user)
}

func (s *service) getByID(ctx context.Context, id uint64) (*User, error) {
	return s.repository.getByID(ctx, id)
}
