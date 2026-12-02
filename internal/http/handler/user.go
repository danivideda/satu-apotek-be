package handler

import (
	"errors"
	"net/http"

	"github.com/danivideda/satu-apotek-be/internal/http/json"
	"github.com/danivideda/satu-apotek-be/internal/http/middleware"
	"github.com/danivideda/satu-apotek-be/internal/repository"
	"github.com/danivideda/satu-apotek-be/internal/service"
)

type userHandler struct {
	repo    repository.Repository
	userSvc *service.User
}

func newUserHandler(repo repository.Repository, userSvc *service.User) *userHandler {
	return &userHandler{repo, userSvc}
}

func (h *userHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var payload struct {
		Username string `json:"username"`
		Password string `json:"password"`
		AppID    string `json:"app_id"`
	}
	if ok := parseAndValidateJSONPayload(w, r, &payload); !ok {
		return
	}

	authOwner, err := middleware.AuthOwnerFromCtx(ctx)
	if err != nil {
		json.ResponseInternalServerError(w, r, err)
		return
	}

	// create user
	user, err := h.userSvc.Create(ctx, payload.Username, payload.Password, payload.AppID, authOwner.ID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrAppIDNotFound):
			json.ResponseBadRequest(w, r, err)
		case errors.Is(err, service.ErrUserAlreadyExists):
			json.ResponseBadRequest(w, r, err)
		default:
			json.ResponseInternalServerError(w, r, err)
		}
		return
	}

	res := map[string]any{
		"username": user.Username,
	}

	if err := json.WriteResponse(w, http.StatusCreated, res); err != nil {
		json.ResponseInternalServerError(w, r, err)
		return
	}
}

func (h *userHandler) GetAllByAppID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, err := middleware.AuthOwnerFromCtx(ctx)
	if err != nil {
		json.ResponseInternalServerError(w, r, err)
		return
	}
}

func (h *userHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userAuth, err := middleware.AuthUserFromCtx(ctx)
	if err != nil {
		json.ResponseInternalServerError(w, r, err)
		return
	}
	if err := json.ResponseOK(w, map[string]any{"userAuthCtx": userAuth}); err != nil {
		json.ResponseInternalServerError(w, r, err)
		return
	}
}
