package service

type Repository interface{}

type Service struct {
	repo Repository
}

func New(r Repository) *Service {
	return &Service{repo: r}
}
