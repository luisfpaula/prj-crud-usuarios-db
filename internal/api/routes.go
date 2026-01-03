package api

import (
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
)

func (api *Api) BindeRoutes() {
	api.Router.Use(middleware.Recoverer)
	api.Router.Use(middleware.RequestID)
	api.Router.Use(middleware.Logger)

	api.Router.Route("/api", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Route("/users", func(r chi.Router) {

				r.Post("/", api.handleCreateUser)           //Cria usuário
				r.Get("/", api.handleGetAllUsers)           //Lista todos os usuários
				r.Get("/{id}", api.handleGetUserByID)       //Busca um usuário específico
				r.Put("/{id}", api.handleUpdateUserByID)    //Atualiza um usuário específico
				r.Delete("/{id}", api.handleDeleteUserByID) //Atualiza um usuário específico

			})
		})
	})
}
