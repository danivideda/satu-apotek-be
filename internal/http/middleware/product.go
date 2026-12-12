package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/danivideda/satu-apotek-be/internal/http/json"
	"github.com/danivideda/satu-apotek-be/internal/service"
	"github.com/go-chi/chi/v5"
)

const productCtx = "ProductCtx"

func (m *AppMiddleware) ProductCtx(next http.Handler) http.Handler {
	fn := func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		// 1. Get productID
		productID, err := strconv.ParseInt(chi.URLParam(r, "productID"), 10, 64)
		if err != nil {
			json.ResponseBadRequest(w, r, fmt.Errorf("%w: must be number", ErrInvalidURLParams))
			return
		}

		// 2. Get product details
		product, err := m.productSvc.GetByID(ctx, productID)
		if err != nil {
			switch {
			case errors.Is(err, service.ErrProductNotFound):
				json.ResponseNotFound(w, r, err)
			default:
				json.ResponseInternalServerError(w, r, err)
			}
			return
		}

		// Check resource belongs to authd pharmacy
		if err := ensureResourceBelongsToAuthPharmacy(ctx, product.PharmacyID, "product"); err != nil {
			switch {
			case errors.Is(err, ErrResourceForbidden):
				json.ResponseNotFound(w, r, err)
			default:
				json.ResponseInternalServerError(w, r, err)
			}
			return
		}

		// 3. Set the context
		ctx = context.WithValue(ctx, productCtx, product)

		next.ServeHTTP(w, r.WithContext(ctx))
	}

	return http.HandlerFunc(fn)
}

func ProductFromCtx(ctx context.Context) (*service.ProductDetail, error) {
	product, ok := ctx.Value(productCtx).(*service.ProductDetail)
	if !ok {
		return nil, fmt.Errorf("%w: ProductCtx", ErrInvalidContextType)
	}
	return product, nil
}
