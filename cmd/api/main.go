package main

import (
	"app/internal/database/migrations"
	"app/internal/httpapi"
	"app/internal/tasks"
	"app/internal/taskstore"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
)

func main() {
	service := tasks.NewService(taskstore.SQLite{})
	handler := httpapi.NewHandler(service)

	laravel.Run(laravel.Options{
		Routes:     laravel.Routes{API: httpapi.Routes(handler)},
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
	})
}
