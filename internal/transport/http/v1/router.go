package v1

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type UserHandler interface {
	Register(w http.ResponseWriter, r *http.Request)
	Login(w http.ResponseWriter, r *http.Request)
}

type TeamsHandler interface {
	CreateTeam(w http.ResponseWriter, r *http.Request)
	GetTeams(w http.ResponseWriter, r *http.Request)
	Invite(w http.ResponseWriter, r *http.Request)
}

func NewV1Router(uh UserHandler, th TeamsHandler) http.Handler {
	r := chi.NewRouter()

	r.Route("/api/v1", func(r chi.Router) {
		// public
		r.Post("/register", uh.Register)
		r.Post("/login", uh.Login)

		// protected (JWT middleware будет добавлен сюда)
		r.Group(func(r chi.Router) {
			// r.Use(middleware.Auth)
			r.Post("/teams", th.CreateTeam)
			r.Get("/teams", th.GetTeams)
			r.Post("/teams/{id}/invite", th.Invite)
		})
	})

	return r
}