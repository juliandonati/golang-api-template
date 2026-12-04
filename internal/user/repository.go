package user

type Repository interface {
	GetByID(id uint64) (*User, error)
}

type repository struct{}

func NewRepository() *repository {
	return &repository{}
}

func (r *repository) GetByID(id uint64) (*User, error) {
	// TODO
}
