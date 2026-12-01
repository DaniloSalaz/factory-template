package db

import (
	"strings"
	"testing"
)

// SnapshotDiff decides which golden file each privilege belongs in; no database needed.
func TestSnapshotDiff(t *testing.T) {
	t.Parallel()

	core := []string{"app_runtime schema public USAGE", "app_runtime table public.tenants SELECT"}
	appTable := []string{"app_runtime table public.notes INSERT", "app_runtime table public.notes SELECT"}
	all := append(append([]string{}, core...), appTable...)

	tests := []struct {
		name                string
		coreGolden, appGold []string
		core, all           []string
		want                []string // substrings of the report, in order
		wantNone            []string
		wantMatch           bool
	}{
		{name: "each file lists its own", coreGolden: core, appGold: appTable, core: core, all: all, wantMatch: true},
		{name: "template: no app migration, empty app file", coreGolden: core, core: core, all: core, wantMatch: true},
		{
			name: "an app table's grants go in the app file", coreGolden: core, core: core, all: all,
			want: []string{
				appRuntimePrivilegesName,
				"+ app_runtime table public.notes INSERT",
				"+ app_runtime table public.notes SELECT",
			},
			wantNone: []string{runtimePrivilegesName},
		},
		{
			name: "a core grant goes in the core file", coreGolden: core[:1], appGold: appTable, core: core, all: all,
			want:     []string{runtimePrivilegesName, "+ app_runtime table public.tenants SELECT"},
			wantNone: []string{appRuntimePrivilegesName},
		},
		{
			name:       "an app grant listed in the core file moves to the app file",
			coreGolden: append(append([]string{}, core...), appTable...), core: core, all: all,
			want: []string{
				runtimePrivilegesName, "- app_runtime table public.notes INSERT",
				appRuntimePrivilegesName, "+ app_runtime table public.notes INSERT",
			},
		},
		{
			name:       "a core grant listed in the app file is stale there",
			coreGolden: core, appGold: append(append([]string{}, appTable...), core[1]), core: core, all: all,
			want:     []string{appRuntimePrivilegesName, "- app_runtime table public.tenants SELECT"},
			wantNone: []string{runtimePrivilegesName},
		},
		{
			name: "an app migration revokes a core privilege", coreGolden: core, core: core, all: core[:1],
			want: []string{"revoked by an app migration", "app_runtime table public.tenants SELECT"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := SnapshotDiff(tc.coreGolden, tc.appGold, tc.core, tc.all)
			if tc.wantMatch {
				if got != "" {
					t.Fatalf("SnapshotDiff = %q, want no difference", got)
				}
				return
			}
			rest := got
			for _, w := range tc.want {
				i := strings.Index(rest, w)
				if i < 0 {
					t.Fatalf("report lacks %q (or it is out of order):\n%s", w, got)
				}
				rest = rest[i+len(w):]
			}
			for _, w := range tc.wantNone {
				if strings.Contains(got, w) {
					t.Errorf("report mentions %q:\n%s", w, got)
				}
			}
		})
	}
}
