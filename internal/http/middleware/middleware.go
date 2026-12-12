package middleware

import (
	c "github.com/danivideda/satu-apotek-be/internal/http/cookie"
	"github.com/danivideda/satu-apotek-be/internal/service"
)

type AppMiddleware struct {
	sessionSvc  *service.Session
	pharmacySvc *service.Pharmacy

	productSvc     *service.Product
	productUnitSvc *service.ProductUnit
}

var cookie = c.New()

func New(sessionSvc *service.Session, pharmacySvc *service.Pharmacy, productSvc *service.Product, puSvc *service.ProductUnit) AppMiddleware {
	return AppMiddleware{
		sessionSvc:     sessionSvc,
		pharmacySvc:    pharmacySvc,
		productSvc:     productSvc,
		productUnitSvc: puSvc,
	}
}
