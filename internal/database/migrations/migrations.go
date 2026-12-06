package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

var All = []db.Migration{
	{Name: "2026_12_05_000000_create_tasks_table", Run: createTasksTable},
}

func createTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "tasks", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Boolean("done").Default(false)
	})
}
