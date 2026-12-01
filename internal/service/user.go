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
}

func NewUser(usersRepo repository.UsersRepository) *User {
	return &User{usersRepo}
}

type CreatedUser struct {
	ID       int64
	Username string
}

func (u *User) Create(ctx context.Context, username, password string, pharmacyID int64) (*CreatedUser, error) {
	// create the user under this pharmacyID
	passwordHash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return nil, err
	}

	user, err := u.usersRepo.Create(ctx, username, passwordHash, pharmacyID)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateValue) {
			return nil, fmt.Errorf("%w: %w", err, ErrUserAlreadyExists)
		}
		return nil, err
	}

	return &CreatedUser{ID: user.ID, Username: user.Username}, nil
}
