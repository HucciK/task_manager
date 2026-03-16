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

type TasksHandler interface {
	CreateTask(w http.ResponseWriter, r *http.Request)
	GetTasks(w http.ResponseWriter, r *http.Request)
	EditTask(w http.ResponseWriter, r *http.Request)
	GetTaskHistory(w http.ResponseWriter, r *http.Request)
}

type AuthMiddleware interface {
	Auth(next http.Handler) http.Handler
}

type MetricsMiddleware interface {
	Observe(next http.Handler) http.Handler
}

func NewV1Router(user UserHandler, teams TeamsHandler, tasks TasksHandler, authMiddleware AuthMiddleware, metricsMiddleware MetricsMiddleware) chi.Router {
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(metricsMiddleware.Observe)
		r.Post("/register", user.Register)
		r.Post("/login", user.Login)

		// protected (JWT middleware будет добавлен сюда)
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware.Auth)
			r.Route("/teams", func(r chi.Router) {
				r.Post("/", teams.CreateTeam)
				r.Get("/", teams.GetTeams)
				r.Post("/{id}/invite", teams.Invite)
			})

			r.Route("/tasks", func(r chi.Router) {
				r.Post("/", tasks.CreateTask)
				r.Get("/", tasks.GetTasks)
				r.Put("/{id}", tasks.EditTask)
				r.Get("/{id}/history", tasks.GetTaskHistory)
			})
		})
	})
	return r
}
