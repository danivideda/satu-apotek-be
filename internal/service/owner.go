package service

import "github.com/danivideda/satu-apotek-be/internal/repository"

type Owner struct {
	ownersRepo repository.OwnersRepository
}

func NewOwnerService(ownersRepo repository.OwnersRepository) *Owner {
	return &Owner{
		ownersRepo: ownersRepo,
	}
}

func (s *Owner) Create() error {
	return nil
}
