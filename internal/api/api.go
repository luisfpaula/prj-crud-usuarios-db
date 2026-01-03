package api

import (
	"github.com.br/luisfpaula/prj-crud-usuarios-db/internal/services"
	"github.com/go-chi/chi/v5"
)

type Api struct {
	Router      *chi.Mux
	UserService services.UserService
}
