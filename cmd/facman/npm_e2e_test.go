package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stainedhead/software-factory-manager/internal/domain/inventory"
)

// npmProfile returns a catalog directory with the embedded catalog and a
// profile that wants only Paperclip.
func npmProfile(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../internal/adapter/catalogyaml/embedded/catalog.yaml")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "catalog.yaml"), string(b))
	mustWrite(t, filepath.Join(dir, "profiles", "pc.yaml"), "apiVersion: facman/v1\nprofile: pc\npackages:\n  - paperclip\n")
	return dir
}

// addNode puts a Node.js the user installed first on PATH: node prints
// version, and npm (left out when npmPrefix is "") answers only the
// read-only probes, so an install through it fails the test.
func (f *fixture) addNode(version, npmPrefix string) {
	f.t.Helper()
	dir := filepath.Join(f.home, ".nvm", "versions", "node", "v"+version, "bin")
	scripts := map[string]string{"node": "#!/bin/sh\necho v" + version + "\n"}
	if npmPrefix != "" {
		scripts["npm"] = "#!/bin/sh\ncase \"$1\" in\nprefix) echo " + npmPrefix + ";;\nls) echo '{}';;\n*) echo wrong npm >&2; exit 9;;\nesac\n"
	}
	for name, s := range scripts {
		mustWrite(f.t, filepath.Join(dir, name), s)
		if err := os.Chmod(filepath.Join(dir, name), 0o755); err != nil { //nolint:gosec // test executable
			f.t.Fatal(err)
		}
	}
	for i, kv := range f.o.Environ {
		if v, ok := strings.CutPrefix(kv, "PATH="); ok {
			f.o.Environ[i] = "PATH=" + dir + string(os.PathListSeparator) + v
		}
	}
}

func (f *fixture) ran() []string {
	var out []string
	for _, m := range f.mutating() {
		out = append(out, strings.Join(m, " "))
	}
	return out
}

const (
	installNode      = "brew install node@24"
	installPaperclip = "npm install -g --legacy-peer-deps paperclipai"
)

// Paperclip brings Node.js, and with it npm, when the machine cannot
// already install it: no Node, a Node that is too old, a Node without npm,
// or an npm whose global folder is not the user's. The Node that is there is
// left alone and the new npm does the install.
func TestPaperclipBringsNPM(t *testing.T) {
	tests := []struct {
		name  string
		m     machine
		setup func(f *fixture)
		warn  string
	}{
		{"no Node.js", machine{}, func(*fixture) {}, ""},
		{"no Node.js on Linux", machine{goos: "linux"}, func(*fixture) {}, ""},
		{"no Node.js and no Homebrew", machine{goos: "linux", brew: brewMissing}, func(*fixture) {}, ""},
		{"old Node.js", machine{}, func(f *fixture) { f.addNode("22.24.0", filepath.Join(f.home, "npm22")) }, "node 22.24.0 (nvm) is older than the 24.11 it needs"},
		{"old Node.js and no Homebrew", machine{goos: "linux", brew: brewMissing}, func(f *fixture) { f.addNode("22.24.0", filepath.Join(f.home, "npm22")) }, "older than the 24.11"},
		{"Node.js without npm", machine{}, func(f *fixture) { f.addNode("24.12.0", "") }, "npm is not available"},
		{"npm folder not writable", machine{}, func(f *fixture) {
			mustWrite(f.t, filepath.Join(f.home, "locked", "lib"), "a file, so nothing can be created below it")
			f.addNode("24.12.0", filepath.Join(f.home, "locked"))
		}, "which you cannot write to"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, tt.m)
			tt.setup(f)
			cat := npmProfile(t)
			f.want(0, f.run("plan", "--profile", "pc", "--catalog", cat))
			out := f.stdout.String()
			if i, j := strings.Index(out, installNode), strings.Index(out, installPaperclip); i < 0 || j < i {
				t.Fatalf("want node before paperclip in the plan:\n%s", out)
			}
			if got := strings.Contains(out, "installed next to the copy you already have"); got != (tt.warn != "") || !strings.Contains(out, tt.warn) {
				t.Errorf("want the warning %q:\n%s", tt.warn, out)
			}
			if len(f.mutating()) != 0 {
				t.Fatal("plan changed something")
			}
			f.want(0, f.runTTY("y\n", "apply", "--profile", "pc", "--catalog", cat))
			ran := f.ran()
			if i, j := slices.Index(ran, installNode), slices.Index(ran, installPaperclip); i < 0 || j < i {
				t.Errorf("ran %q", ran)
			}
			for _, id := range []string{"node", "paperclip"} {
				if r := f.records()[id]; r.State != inventory.StateManaged {
					t.Errorf("%s record = %+v", id, r)
				}
			}
			f.want(0, f.runTTY("", "apply", "--profile", "pc", "--catalog", cat))
			if !strings.Contains(f.stdout.String(), "Nothing to install") {
				t.Errorf("second apply:\n%s", f.stdout.String())
			}
		})
	}
}

// A Node.js that is new enough is used as it is: no second Node.js, and the
// npm install waits for nothing, not even a Homebrew bootstrap that Node's
// companions (pnpm, ESLint, Prettier) need.
func TestPaperclipUsesCurrentNode(t *testing.T) {
	for _, brew := range []brewState{brewOnPath, brewMissing} {
		f := newFixture(t, machine{goos: "linux", brew: brew})
		f.addNode("24.12.0", filepath.Join(f.home, "npm24"))
		f.want(0, f.run("plan", "--json", "--profile", "pc", "--catalog", npmProfile(t)))
		found := false
		for _, a := range actions(f.doc()) {
			switch argv(a, 0) {
			case installNode:
				t.Error("a second Node.js is planned")
			case installPaperclip:
				found = true
				if deps, _ := a["depends_on"].([]any); len(deps) != 0 {
					t.Errorf("paperclip depends on %v, want nothing", deps)
				}
			}
		}
		if !found {
			t.Error("paperclip is not planned")
		}
	}
}

// A file at the path npm would link is a conflict, reported and not touched.
func TestPaperclipConflict(t *testing.T) {
	f := newFixture(t, machine{})
	mustWrite(t, filepath.Join(f.prefix, "bin", "paperclipai"), "stray") // not executable, so not detected
	f.want(0, f.run("plan", "--profile", "pc", "--catalog", npmProfile(t)))
	if out := f.stdout.String(); strings.Contains(out, installPaperclip) || !strings.Contains(out, "paperclip: conflict") {
		t.Errorf("plan:\n%s", out)
	}
}
