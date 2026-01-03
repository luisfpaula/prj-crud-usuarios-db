package api

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com.br/luisfpaula/prj-crud-usuarios-db/internal/jsonutils"
	"github.com.br/luisfpaula/prj-crud-usuarios-db/internal/services"
	"github.com.br/luisfpaula/prj-crud-usuarios-db/internal/usecase/user"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (api *Api) handleCreateUser(w http.ResponseWriter, r *http.Request) {

	data, problems, err := jsonutils.DecodeValidJson[user.CreateUserReq](r)

	if err != nil {
		_ = jsonutils.EncodeJson(w, r, http.StatusUnprocessableEntity, problems)
		return
	}

	id, err := api.UserService.CreateUser(
		r.Context(),
		data.FirstName,
		data.LastName,
		data.Biography,
	)

	if err != nil {
		jsonutils.EncodeJson(
			w,
			r,
			http.StatusUnprocessableEntity,
			map[string]any{"error": "internal server error"})
		return
	}

	_ = jsonutils.EncodeJson(
		w,
		r,
		http.StatusOK,
		map[string]any{"user_id": id})

}

func (api *Api) handleGetAllUsers(w http.ResponseWriter, r *http.Request) {

	users, err := api.UserService.GetAllUsers(r.Context())

	if err != nil {
		jsonutils.EncodeJson(
			w,
			r,
			http.StatusUnprocessableEntity,
			map[string]any{"error": "internal server error"})
		return
	}

	_ = jsonutils.EncodeJson(
		w,
		r,
		http.StatusOK,
		users)

}

func (api *Api) handleGetUserByID(w http.ResponseWriter, r *http.Request) {
	rawUserID := chi.URLParam(r, "id")

	userID, err := uuid.Parse(rawUserID)

	if err != nil {
		jsonutils.EncodeJson(w, r, http.StatusBadRequest, map[string]any{
			"message": "invalid user id - must be a valid uuid",
		})
		return
	}

	user, err := api.UserService.GetUserByID(r.Context(), userID)

	if err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			jsonutils.EncodeJson(w, r, http.StatusNotFound, map[string]any{
				"message": "no user with given id",
			})
			return
		}
		jsonutils.EncodeJson(w, r, http.StatusInternalServerError, map[string]any{
			"message": "unexpected error, try again later",
		})
		return
	}

	jsonutils.EncodeJson(w, r, http.StatusOK, user)

}

func (api *Api) handleUpdateUserByID(w http.ResponseWriter, r *http.Request) {
	slog.Info("handleUpdateUserByID")
}

func (api *Api) handleDeleteUserByID(w http.ResponseWriter, r *http.Request) {
	rawUserID := chi.URLParam(r, "id")

	userID, err := uuid.Parse(rawUserID)

	if err != nil {
		jsonutils.EncodeJson(w, r, http.StatusBadRequest, map[string]any{
			"message": "invalid user id - must be a valid uuid",
		})
		return
	}

	user, err := api.UserService.GetUserByID(r.Context(), userID)

	if err != nil {
		if errors.Is(err, services.ErrUserNotFound) {
			jsonutils.EncodeJson(w, r, http.StatusNotFound, map[string]any{
				"message": "no user with given id",
			})
			return
		}
		jsonutils.EncodeJson(w, r, http.StatusInternalServerError, map[string]any{
			"message": "unexpected error, try again later",
		})
		return
	}

	err = api.UserService.DeleteUserByID(r.Context(), user.ID)

	if err != nil {
		jsonutils.EncodeJson(w, r, http.StatusInternalServerError, map[string]any{
			"message": "unexpected error, try again later",
		})
		return
	}
	jsonutils.EncodeJson(w, r, http.StatusOK, user)
}
