package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/danivideda/satu-apotek-be/internal/http/json"
	"github.com/danivideda/satu-apotek-be/internal/service"
	"github.com/go-chi/chi/v5"
)

type productUnitHandler struct {
	puSvc *service.ProductUnit
}

func newProductUnitHandler(productUnitSvc *service.ProductUnit) *productUnitHandler {
	return &productUnitHandler{productUnitSvc}
}

func (h *productUnitHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	unitID, err := strconv.ParseInt(chi.URLParam(r, "unitID"), 10, 64)
	if err != nil {
		json.ResponseBadRequest(w, r, err)
		return
	}

	productUnit, err := h.puSvc.GetByID(ctx, unitID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrProductUnitNotFound):
			json.ResponseNotFound(w, r, err)
		default:
			json.ResponseInternalServerError(w, r, err)
		}
		return
	}

	if err := json.ResponseOK(w, productUnit); err != nil {
		json.ResponseInternalServerError(w, r, err)
		return
	}
}

func (h *productUnitHandler) Update(w http.ResponseWriter, r *http.Request) {
	// TODO
}
