package user

import "context"

type Service interface {
	GetByID(ctx context.Context, id uint64) (*User, error)
}

type service struct {
	repository Repository
}

func NewService(r Repository) Service {
	return &service{repository: r}
}

func (s *service) GetByID(ctx context.Context, id uint64) (*User, error) {
	return s.repository.GetByID(ctx, id)
}
