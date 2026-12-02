package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/alexedwards/argon2id"
	"github.com/danivideda/satu-apotek-be/internal/repository"
)

type User struct {
	usersRepo repository.UsersRepository
	pharmacySvc *Pharmacy
}

func NewUser(usersRepo repository.UsersRepository, pharmacySvc *Pharmacy) *User {
	return &User{usersRepo, pharmacySvc}
}

type CreatedUser struct {
	ID       int64
	Username string
}

func (u *User) Create(ctx context.Context, username, password string, appID string, ownerID int64) (*CreatedUser, error) {
	pharmacy, err := u.pharmacySvc.GetByAppIDForOwner(ctx, appID, ownerID)
	if err != nil {
		return nil, err
	}

	// create the user under this pharmacyID
	passwordHash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return nil, err
	}

	user, err := u.usersRepo.Create(ctx, username, passwordHash, pharmacy.ID)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateValue) {
			return nil, fmt.Errorf("%w: %w", err, ErrUserAlreadyExists)
		}
		return nil, err
	}

	return &CreatedUser{ID: user.ID, Username: user.Username}, nil
}
