package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/danivideda/satu-apotek-be/internal/http/json"
	"github.com/danivideda/satu-apotek-be/internal/http/middleware"
	"github.com/danivideda/satu-apotek-be/internal/repository"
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

	authPharmacy, err := middleware.AuthPharmacyFromCtx(ctx)
	if err != nil {
		json.ResponseInternalServerError(w, r, err)
		return
	}

	unitID, err := strconv.ParseInt(chi.URLParam(r, "unitID"), 10, 64)
	if err != nil {
		json.ResponseBadRequest(w, r, err)
		return
	}

	productUnit, err := h.puSvc.GetByID(ctx, authPharmacy.PharmacyID, unitID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			json.ResponseNotFound(w, r, err)
			return
		default:
			json.ResponseInternalServerError(w, r, err)
		}
		return
	}

	productUnit.PharmacyID = 0 // don't expose PharmacyID to user
	if err := json.ResponseOK(w, productUnit); err != nil {
		json.ResponseInternalServerError(w, r, err)
		return
	}
}

func (h *productUnitHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	authPharmacy, err := middleware.AuthPharmacyFromCtx(ctx)
	if err != nil {
		json.ResponseUnauthorized(w, r, err)
		return
	}

	var payload struct {
		Name  string `json:"name" validate:"required"`
		Label string `json:"label" validate:"required"`
	}
	if ok := parseAndValidateJSONPayload(w, r, &payload); !ok {
		return
	}
	newUnit, err := h.puSvc.Create(ctx, authPharmacy.PharmacyID, payload.Name, payload.Label)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateValue) {
			json.ResponseConflict(w, r, err)
			return
		}
		json.ResponseInternalServerError(w, r, err)
		return
	}

	if err := json.ResponseCreated(w, newUnit); err != nil {
		json.ResponseInternalServerError(w, r, err)
		return
	}
}

func (h *productUnitHandler) Update(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	authPharmacy, err := middleware.AuthPharmacyFromCtx(ctx)
	if err != nil {
		json.ResponseInternalServerError(w, r, err)
		return
	}

	unitID, err := strconv.ParseInt(chi.URLParam(r, "unitID"), 10, 64)
	if err != nil {
		json.ResponseBadRequest(w, r, err)
		return
	}

	var payload struct {
		LabelDoUpdate bool   `json:"label_do_update"`
		Label         string `json:"label"`
		NameDoUpdate  bool   `json:"name_do_update"`
		Name          string `json:"name"`
		PharmacyID    int64  `json:"pharmacy_id"`
	}
	if ok := parseAndValidateJSONPayload(w, r, &payload); !ok {
		return
	}

	updatedProductUnit, err := h.puSvc.Update(ctx, service.ProductUnitUpdateInput{
		UnitID: unitID,
		Label:  payload.Label,
		Name:   payload.Name,

		PharmacyID:    authPharmacy.PharmacyID,
		NameDoUpdate:  payload.NameDoUpdate,
		LabelDoUpdate: payload.LabelDoUpdate,
	})
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			json.ResponseNotFound(w, r, err)
		case errors.Is(err, repository.ErrDuplicateValue):
			json.ResponseBadRequest(w, r, err)
		default:
			json.ResponseInternalServerError(w, r, err)
		}
		return
	}

	updatedProductUnit.PharmacyID = 0
	if err := json.ResponseOK(w, updatedProductUnit); err != nil {
		json.ResponseInternalServerError(w, r, err)
		return
	}
}

func (h *productUnitHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	authPharmacy, err := middleware.AuthPharmacyFromCtx(ctx)
	if err != nil {
		json.ResponseInternalServerError(w, r, err)
		return
	}

	unitID, err := strconv.ParseInt(chi.URLParam(r, "unitID"), 10, 64)
	if err != nil {
		json.ResponseBadRequest(w, r, err)
		return
	}

	meta, err := h.puSvc.Delete(ctx, authPharmacy.PharmacyID, unitID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			json.ResponseNotFound(w, r, err)
		case errors.Is(err, repository.ErrForeignKeyViolation):
			json.ResponseConflictWithMeta(w, r, err, *meta)
		default:
			json.ResponseInternalServerError(w, r, err)
		}
		return
	}

}
