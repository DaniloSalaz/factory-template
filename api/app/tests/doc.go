// Package tests holds the app's black-box integration tests: each one drives a module
// through its module.go (New + Register, on an httptest server or calling its exported
// API) against a real Postgres migrated with the core's and the app's migrations
// (testkit.Start(t, migrationsets.All()...)), the database `api migrate` builds.
//
// Where each kind of test goes (AGENTS.md): a domain or use-case test next to its code,
// with fakes of the ports; an adapter test next to the adapter (it uses the module's
// interior); a black-box test here. [module-boundaries] keeps this package outside every
// module, so it can import a module's root package only; package app itself is for main
// alone ([core-imports-app]).
//
// Files need the "integration" build tag (`//go:build integration`): `mise run
// test:integration` runs them and `mise run test` leaves them out.
package tests
