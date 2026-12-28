package npm

import (
	"context"
	"slices"
	"testing"

	"github.com/stainedhead/software-factory-manager/internal/domain/catalog"
	"github.com/stainedhead/software-factory-manager/internal/domain/plan"
)

func TestInstallActions(t *testing.T) {
	tests := []struct {
		name string
		step catalog.InstallStep
		want []string
	}{
		{"plain", catalog.InstallStep{Backend: catalog.BackendNPM, ID: "pkg"}, []string{"npm", "install", "-g", "pkg"}},
		{"legacy peer deps", catalog.InstallStep{Backend: catalog.BackendNPM, ID: "paperclipai", LegacyPeerDeps: true}, []string{"npm", "install", "-g", "--legacy-peer-deps", "paperclipai"}},
		{"scoped pin", catalog.InstallStep{Backend: catalog.BackendNPM, ID: "@a/b", Version: "1.2.3"}, []string{"npm", "install", "-g", "@a/b@1.2.3"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			acts, err := New(func() string { return "/p" }).InstallActions(context.Background(), catalog.Entry{ID: "x"}, tt.step)
			if err != nil || len(acts) != 1 || !slices.Equal(acts[0].Commands[0].Argv, tt.want) {
				t.Fatalf("InstallActions = %+v, %v; want %q", acts, err, tt.want)
			}
			c := acts[0].Commands[0]
			if acts[0].Kind != plan.ActionInstall || acts[0].PackageID != "x" || !c.Mutating || c.NeedsSudo || c.Interactive {
				t.Errorf("action = %+v", acts[0])
			}
			acts[0].ID = 1
			if err := (plan.Plan{Actions: acts}).Validate(func(string) bool { return true }); err != nil {
				t.Errorf("the plan rejects its own command: %v", err)
			}
		})
	}
	if _, err := New(func() string { return "" }).InstallActions(context.Background(), catalog.Entry{}, catalog.InstallStep{Backend: catalog.BackendBrewCask}); err == nil {
		t.Error("a brew step was accepted")
	}
}

func TestLinkPathsAndPorts(t *testing.T) {
	prefix := ""
	b := New(func() string { return prefix })
	e := catalog.Entry{Detect: catalog.DetectSpec{Commands: []string{"a", "b"}}}
	ctx := context.Background()
	if got, err := b.LinkPaths(ctx, e, catalog.InstallStep{}); got != nil || err != nil || b.Available(ctx) {
		t.Errorf("unknown prefix: %v, %v", got, err)
	}
	prefix = "/p" // read on every call: it changes during a run
	if got, _ := b.LinkPaths(ctx, e, catalog.InstallStep{}); !slices.Equal(got, []string{"/p/bin/a", "/p/bin/b"}) || !b.Available(ctx) {
		t.Errorf("link paths = %v", got)
	}
	tapped, trusted, err := b.TapState(ctx, catalog.InstallStep{})
	if !tapped || !trusted || err != nil || b.ID() != catalog.BackendNPM || b.Capabilities().NeedsSudo {
		t.Error("ports")
	}
}
