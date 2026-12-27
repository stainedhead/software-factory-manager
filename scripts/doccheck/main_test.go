package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"
)

const goodNote = "# Guide\n\n> **Status: planned for Increment 3.** Not yet: `-cl` exits 64 until then.\n\nBody\n"

func repo(makefile, agents string, guide string) fstest.MapFS {
	fsys := fstest.MapFS{
		"Makefile":  {Data: []byte(makefile)},
		"AGENTS.md": {Data: []byte(agents)},
		"README.md": {Data: []byte("bash install.sh --version X.Y.Z\n")},

		"scripts/install/install.sh": {Data: []byte("VERSION=\"${FACMAN_VERSION:-}\"\n")},
	}
	for _, g := range FutureGuides {
		fsys[g] = &fstest.MapFile{Data: []byte(goodNote)}
	}
	if guide != "" {
		fsys[FutureGuides[0]] = &fstest.MapFile{Data: []byte(guide)}
	}
	return fsys
}

const agentsOK = "# A\n\n## Commands\n\n| Command | Purpose |\n|---|---|\n| `make build` | b |\n| `make fuzz` (`FUZZTIME=30s`) | f |\n\n## Next\n| `make lint` | outside the table |\n"

func TestCheck(t *testing.T) {
	tests := []struct {
		name, makefile, agents, guide, want string
	}{
		{"all listed", ".PHONY: build fuzz\n", agentsOK, "", ""},
		{"target missing", ".PHONY: build fuzz lint\n", agentsOK, "", "no row for make lint"},
		{"no commands section", ".PHONY: build\n", "# A\n", "", "no row for make build"},
		{"no phony", "build:\n", agentsOK, "", "no .PHONY line"},
		{"guide without note", ".PHONY: build\n", agentsOK, "# Guide\n\nBody\n", "configuration-list.md: no status note"},
		{"note too late", ".PHONY: build\n", agentsOK, "# Guide\n\nIntro\n" + goodNote, "configuration-list.md: no status note"},
		{"note without exit code", ".PHONY: build\n", agentsOK, "# G\n\n> **Status: planned for Increment 3.** Soon.\n", "no status note"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			problems, err := check(repo(tt.makefile, tt.agents, tt.guide))
			if err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			code := report(&out, problems)
			if tt.want == "" {
				if code != 0 {
					t.Errorf("exit %d: %s", code, out.String())
				}
				return
			}
			if code != 1 || !strings.Contains(out.String(), tt.want) {
				t.Errorf("exit %d, output %q; want 1 and %q", code, out.String(), tt.want)
			}
		})
	}
}

func TestCheckMissingFiles(t *testing.T) {
	for _, drop := range []string{"Makefile", "AGENTS.md", "README.md", "scripts/install/install.sh", FutureGuides[2]} {
		fsys := repo(".PHONY: build\n", agentsOK, "")
		delete(fsys, drop)
		if _, err := check(fsys); err == nil {
			t.Errorf("no error without %s", drop)
		}
	}
}

// Install docs never name a facman release, because the number goes stale
// with the next tag.
func TestReleaseProblems(t *testing.T) {
	tests := []struct {
		name, text string
		want       int // problem line, 0 for none
	}{
		{"shell variable", "```sh\nVERSION=1.2.1   # the release you want\n```\n", 2},
		{"installer option", "bash install.sh --version 1.2.1\n", 1},
		{"installer option with equals", "bash install.sh --version=v1.2.1\n", 1},
		{"installer environment variable", "x\n\nFACMAN_VERSION=1.4 bash install.sh\n", 3},
		{"archive name", "curl -LO facman_1.2.1_linux_amd64.tar.gz\n", 1},
		{"download link", "https://github.com/stainedhead/software-factory-manager/releases/download/v1.2.1/checksums.txt\n", 1},
		{"tag in backticks", "tag `v1.2.1` gives `1.2.1`\n", 1},
		{"placeholder", "bash install.sh --version X.Y.Z\nfacman_<version>_linux_amd64.tar.gz\n", 0},
		{"resolved at run time", "VERSION=$(curl -fsSL \"$LATEST\")\nVERSION=${VERSION##*/v}\n", 0},
		{"when a feature arrived", "Disk images ship from v1.4.0 on.\n", 0},
		{"another tool", "node --version prints 24.11; facman setup --ref v1.2.0\n", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := releaseProblems("doc.md", tt.text)
			if tt.want == 0 {
				if len(got) != 0 {
					t.Errorf("problems = %q, want none", got)
				}
				return
			}
			if len(got) != 1 || !strings.HasPrefix(got[0], fmt.Sprintf("doc.md:%d: ", tt.want)) {
				t.Errorf("problems = %q, want one on line %d", got, tt.want)
			}
		})
	}
}

func TestCheckScansInstallDocs(t *testing.T) {
	for _, name := range []string{"README.md", "user-docs/getting-started.md", "scripts/install/install.sh", "scripts/dmg/INSTALL.txt"} {
		t.Run(name, func(t *testing.T) {
			fsys := repo(".PHONY: build\n", agentsOK, "")
			fsys[name] = &fstest.MapFile{Data: []byte("install.sh --version 1.2.1\n")}
			problems, err := check(fsys)
			if err != nil {
				t.Fatal(err)
			}
			if len(problems) != 1 || !strings.HasPrefix(problems[0], name+":1: ") {
				t.Errorf("problems = %q, want one in %s", problems, name)
			}
		})
	}
}
