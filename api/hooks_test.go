package main

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"chaskicode.dev/saas/app"
	"chaskicode.dev/saas/core/kit/db"
)

type plainModule struct{}

func (plainModule) Register(*http.ServeMux) {}

type seedingModule struct {
	plainModule
	name string
}

func (seedingModule) OnTenantCreated(context.Context, db.Querier, uuid.UUID) error { return nil }

// Only the modules that implement app.TenantCreatedHook are hooks, in the order of
// app.Modules.
func TestTenantCreatedHooks(t *testing.T) {
	t.Parallel()

	first, second := seedingModule{name: "first"}, seedingModule{name: "second"}
	hooks := tenantCreatedHooks([]app.Module{first, plainModule{}, second})
	if len(hooks) != 2 || hooks[0] != first || hooks[1] != second {
		t.Fatalf("hooks = %v, want [first second]", hooks)
	}
	if hooks := tenantCreatedHooks([]app.Module{plainModule{}}); len(hooks) != 0 {
		t.Fatalf("hooks = %v, want none", hooks)
	}
}
