package metamodel_test

import (
	"context"
	"slices"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/schema"
)

// migrate boots an in-memory sqlite app whose only migration creates table
// with define, and returns the context of that app.
func migrate(t testing.TB, table string, define func(*schema.Blueprint)) context.Context {
	t.Helper()

	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Migrations: []db.Migration{{
			Name: "2026_01_01_000000_create_" + table,
			Run: func(ctx context.Context) error {
				return schema.Create(ctx, table, define)
			},
		}},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)

	return client.Context()
}

// columnTypes returns the database type of each column of table by name.
func columnTypes(t testing.TB, ctx context.Context, table string) map[string]string {
	t.Helper()

	columns, err := schema.Columns(ctx, table)
	if err != nil {
		t.Fatalf("reading columns: %v", err)
	}
	types := make(map[string]string, len(columns))
	for _, column := range columns {
		types[column.Name] = column.Type
	}

	return types
}

// assertIndex fails the test unless table has an index with that name over
// exactly those columns.
func assertIndex(t testing.TB, ctx context.Context, table, name string, columns []string) {
	t.Helper()

	indexes, err := schema.Indexes(ctx, table)
	if err != nil {
		t.Fatalf("reading indexes: %v", err)
	}
	for _, index := range indexes {
		if index.Name == name {
			if !slices.Equal(index.Columns, columns) {
				t.Fatalf("index %q covers %v, want %v", name, index.Columns, columns)
			}

			return
		}
	}
	t.Fatalf("index %q not found in %+v", name, indexes)
}
