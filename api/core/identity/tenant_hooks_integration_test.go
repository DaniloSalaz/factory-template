//go:build integration

package identity_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"chaskicode.dev/saas/core/identity"
	"chaskicode.dev/saas/core/kit/db"
)

// seedModule is an app module that seeds every new tenant with one row of
// tenant_seeds, as app.TenantCreatedHook describes. With fail set, it writes the row and
// then fails.
type seedModule struct {
	fail bool
}

var _ identity.TenantCreatedHook = seedModule{}

var errSeed = errors.New("seed module failed on purpose")

func (m seedModule) OnTenantCreated(ctx context.Context, tx db.Querier, tenantID uuid.UUID) error {
	// RLS: the WITH CHECK of tenant_isolation passes only if the tenant is already set.
	if _, err := tx.Exec(ctx, `INSERT INTO tenant_seeds (tenant_id, label) VALUES ($1, 'default')`, tenantID); err != nil {
		return fmt.Errorf("seed: %w", err)
	}
	if m.fail {
		return errSeed
	}
	return nil
}

// createSeedsTable creates, as an app migration would, a tenant table with forced RLS and
// app_runtime's grants. The identity tests' database has only the core's migrations.
func createSeedsTable(e *env) {
	e.t.Helper()
	e.exec(`CREATE TABLE IF NOT EXISTS tenant_seeds (
		id        uuid PRIMARY KEY DEFAULT uuidv7(),
		tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
		label     text NOT NULL
	)`)
	e.exec(`ALTER TABLE tenant_seeds ENABLE ROW LEVEL SECURITY`)
	e.exec(`ALTER TABLE tenant_seeds FORCE ROW LEVEL SECURITY`)
	e.exec(`DROP POLICY IF EXISTS tenant_isolation ON tenant_seeds`)
	// The very policy of a core tenant table, copied: only core/kit/db names the RLS
	// variables ([rls-vars-only-in-db]).
	e.exec(`DO $$ DECLARE expr text; BEGIN
		SELECT pg_get_expr(polqual, polrelid) INTO STRICT expr FROM pg_policy
		WHERE polrelid = 'invitations'::regclass AND polname = 'tenant_isolation';
		EXECUTE format('CREATE POLICY tenant_isolation ON tenant_seeds AS PERMISSIVE FOR ALL USING (%s) WITH CHECK (%s)', expr, expr);
	END $$`)
	e.exec(`GRANT SELECT, INSERT ON tenant_seeds TO app_runtime`)
}

func TestTenants_CreateRunsTheHooks(t *testing.T) {
	e := newEnv(t, options{})
	createSeedsTable(e)

	t.Run("in the tenant's transaction", func(t *testing.T) {
		e.module.SetTenantCreatedHooks([]identity.TenantCreatedHook{seedModule{}})
		_, b := e.signedIn()
		slug := fmt.Sprintf("seeded-%d", time.Now().UnixNano())

		res := b.tenantJSON("", http.MethodPost, "/tenants", map[string]string{"name": "Seeded", "slug": slug})
		if res.status != http.StatusCreated {
			t.Fatalf("create: %d %s", res.status, res.body)
		}
		var created struct{ ID string }
		if err := json.Unmarshal(res.body, &created); err != nil {
			t.Fatal(err)
		}
		if n := e.count(`SELECT count(*) FROM tenant_seeds WHERE tenant_id = $1 AND label = 'default'`, created.ID); n != 1 {
			t.Fatalf("seed rows of the new tenant = %d, want 1", n)
		}
	})

	t.Run("a failing hook leaves neither tenant nor row", func(t *testing.T) {
		e.module.SetTenantCreatedHooks([]identity.TenantCreatedHook{seedModule{}, seedModule{fail: true}})
		_, b := e.signedIn()
		slug := fmt.Sprintf("unseeded-%d", time.Now().UnixNano())
		seedsBefore := e.count(`SELECT count(*) FROM tenant_seeds`)

		res := b.tenantJSON("", http.MethodPost, "/tenants", map[string]string{"name": "Unseeded", "slug": slug})
		if res.status != http.StatusInternalServerError {
			t.Fatalf("create with a failing hook: %d %s, want 500", res.status, res.body)
		}
		if n := e.count(`SELECT count(*) FROM tenants WHERE slug = $1`, slug); n != 0 {
			t.Fatalf("tenants with slug %s = %d, want 0", slug, n)
		}
		if n := e.count(`SELECT count(*) FROM tenant_seeds`); n != seedsBefore {
			t.Fatalf("seed rows = %d, want %d: the failed creation left rows behind", n, seedsBefore)
		}
	})
}
