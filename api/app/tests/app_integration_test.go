//go:build integration

package tests_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"chaskicode.dev/saas/tests/testkit"
	"chaskicode.dev/saas/tests/testkit/migrationsets"
)

// The starting point of every black-box test of an app module: the database `api migrate`
// builds (core + app), reached as app_runtime like the API. A module's test then builds
// it with <m>.New(<m>.Deps{DB: db.New(pool), ...}) and mounts it on a ServeMux
// (Register) behind httptest, or calls what its module.go exports. Only package main
// imports package app ([core-imports-app]), so the tests import the modules themselves.
func TestAppMigrationsApplyOverTheCore(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test: needs Docker")
	}
	pg := testkit.Start(t, migrationsets.All()...)

	pool, err := pgxpool.New(t.Context(), pg.RuntimeURL)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(pool.Close)

	// The app's migrations ran, with their own version table.
	var applied bool
	if err := pool.QueryRow(t.Context(),
		`SELECT EXISTS (SELECT 1 FROM pg_tables WHERE tablename = 'goose_app_db_version')`).Scan(&applied); err != nil {
		t.Fatal(err)
	}
	if !applied {
		t.Fatal("goose_app_db_version is missing: the app's migrations did not run")
	}
}
