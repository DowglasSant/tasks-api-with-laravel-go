package taskstore

import (
	"context"

	"app/internal/tasks"

	"go.laravel.com/db"
)

type SQLite struct{}

func (SQLite) List(ctx context.Context) ([]tasks.Task, error) {
	return db.Select[tasks.Task](ctx, "SELECT id, title, done FROM tasks ORDER BY id")
}

func (SQLite) Find(ctx context.Context, id int64) (tasks.Task, error) {
	return db.SelectOne[tasks.Task](ctx, "SELECT id, title, done FROM tasks WHERE id = ?", id)
}

func (SQLite) Create(ctx context.Context, title string, done bool) (tasks.Task, error) {
	return db.SelectOne[tasks.Task](ctx,
		"INSERT INTO tasks (title, done) VALUES (?, ?) RETURNING id, title, done", title, done)
}

func (SQLite) Update(ctx context.Context, id int64, title string, done bool) (tasks.Task, error) {
	return db.SelectOne[tasks.Task](ctx,
		"UPDATE tasks SET title = ?, done = ? WHERE id = ? RETURNING id, title, done", title, done, id)
}

func (SQLite) Delete(ctx context.Context, id int64) error {
	_, err := db.SelectOne[int64](ctx, "DELETE FROM tasks WHERE id = ? RETURNING id", id)
	return err
}
