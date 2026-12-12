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

const productUnitCtx = "ProductUnitCtx"

func (m *AppMiddleware) ProductUnitCtx(next http.Handler) http.Handler {
	fn := func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		productUnitID, err := strconv.ParseInt(chi.URLParam(r, "unitID"), 10, 64)
		if err != nil {
			json.ResponseBadRequest(w, r, fmt.Errorf("%w: must be number", ErrInvalidURLParams))
			return
		}

		productUnit, err := m.productUnitSvc.GetByID(ctx, productUnitID)
		if err != nil {
			switch {
			case errors.Is(err, service.ErrProductUnitNotFound):
				json.ResponseNotFound(w, r, err)
			default:
				json.ResponseInternalServerError(w, r, err)
			}
			return
		}

		// Check if resource belongs to current authd pharmacy
		if err := ensureResourceBelongsToAuthPharmacy(ctx, productUnit.PharmacyID, "product unit"); err != nil {
			switch {
			case errors.Is(err, ErrResourceForbidden):
				json.ResponseNotFound(w, r, err)
			default:
				json.ResponseInternalServerError(w, r, err)
			}
			return
		}

		ctx = context.WithValue(ctx, productUnitCtx, productUnit)

		next.ServeHTTP(w, r.WithContext(ctx))
	}
	return http.HandlerFunc(fn)
}

func ProductUnitFromCtx(ctx context.Context) (*service.ProductUnitOutput, error) {
	pu, ok := ctx.Value(productUnitCtx).(*service.ProductUnitOutput)
	if !ok {
		return nil, fmt.Errorf("%w: ProductUnitCtx", ErrInvalidContextType)
	}
	return pu, nil
}