package user

type Service interface {
	GetByID(id uint64) (*User, error)
}

type service struct {
	repository Repository
}

func NewService(r Repository) *service {
	return &service{repository: r}
}

func (s *service) GetByID(id uint64) (*User, error) {
	return s.repository.GetByID(id)
}
