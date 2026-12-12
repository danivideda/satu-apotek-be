package middleware

import "errors"

var (
	ErrBearerInvalid = errors.New("authorization header is not in 'Bearer <token>' format")
	ErrBearerEmpty   = errors.New("token part of the authorization header is empty")
	ErrAuthMissing   = errors.New("authorization header is missing")
	ErrInvalidRole   = errors.New("invalid role inside JWT")

	ErrUserNotInAuthdPharmacy = errors.New("user doesn't belong in current authd pharmacy")

	ErrInvalidContextType = errors.New("invalid context type")

	ErrResourceForbidden = errors.New("resource is forbidden")

	ErrInvalidURLParams = errors.New("invalid URL params")
)
