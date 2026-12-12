package handler

import (
	"net/http"

	"github.com/danivideda/satu-apotek-be/internal/http/json"
	"github.com/danivideda/satu-apotek-be/internal/http/middleware"
	"github.com/danivideda/satu-apotek-be/internal/service"
)

type productUnitHandler struct {
	puSvc *service.ProductUnit
}

func newProductUnitHandler(productUnitSvc *service.ProductUnit) *productUnitHandler {
	return &productUnitHandler{productUnitSvc}
}

func (h *productUnitHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	productUnit, err := middleware.ProductUnitFromCtx(ctx)
	if err != nil {
		json.ResponseInternalServerError(w, r, err)
		return
	}

	productUnit.PharmacyID = 0 // don't expose PharmacyID to user
	if err := json.ResponseOK(w, productUnit); err != nil {
		json.ResponseInternalServerError(w, r, err)
		return
	}
}

func (h *productUnitHandler) Update(w http.ResponseWriter, r *http.Request) {
	// TODO
}
