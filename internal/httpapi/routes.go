package httpapi

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

func Routes(handler *Handler) func(*routing.Router, *config.Config) {
	return func(route *routing.Router, _ *config.Config) {
		route.Get("/tasks", handler.Index)
		route.Post("/tasks", handler.Store)
		route.Get("/tasks/{id}", handler.Show).Where("id", routing.Number)
		route.Put("/tasks/{id}", handler.Update).Where("id", routing.Number)
		route.Delete("/tasks/{id}", handler.Destroy).Where("id", routing.Number)
	}
}
