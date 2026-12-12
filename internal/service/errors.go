package service

import (
	"errors"
)

var (
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrTypeAssertionFailed = errors.New("type assertion failed")
	ErrInvalidSession      = errors.New("session invalid")
	ErrUserForbidden       = errors.New("user doesn't belong in current pharmacy session")

	ErrPharmacyCodeExpiredOrNotFound = errors.New("code not found or expired")

	ErrCreateItem = errors.New("cannot create new item")
	ErrUserAlreadyExists = errors.New("user already exists")

	ErrAppIDNotFound = errors.New("appID not found")

	ErrProductNotFound = errors.New("Product not found")
	ErrProductUnitNotFound = errors.New("ProductUnit not found")
)
