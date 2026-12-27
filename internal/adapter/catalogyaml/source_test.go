package catalogyaml

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stainedhead/software-factory-manager/internal/domain/catalog"
	"github.com/stainedhead/software-factory-manager/internal/domain/failure"
	"github.com/stainedhead/software-factory-manager/internal/domain/platform"
)

var increment1 = catalog.BackendSet{catalog.BackendBrewFormula: true, catalog.BackendBrewCask: true}

func loadEmbedded(t *testing.T) catalog.Catalog {
	t.Helper()
	c, err := Embedded("1.2.3").Load(context.Background())
	if err != nil {
		t.Fatalf("embedded catalog: %v", err)
	}
	return c
}

func entry(t *testing.T, c catalog.Catalog, id string) catalog.Entry {
	t.Helper()
	e, ok := c.Entry(id)
	if !ok {
		t.Fatalf("catalog has no %s", id)
	}
	return e
}

func TestEmbeddedCatalogContents(t *testing.T) {
	c := loadEmbedded(t)
	if c.Revision != "embedded:1.2.3" {
		t.Errorf("revision = %q", c.Revision)
	}
	if got := Embedded("").revision; got != "embedded:dev" {
		t.Errorf("empty version revision = %q", got)
	}
	fr040 := []string{"claude-code", "claude-desktop", "copilot-cli", "github-copilot-app", "antigravity-cli", "codex",
		"hermes-agent", "orca", "t3-code", "paperclip", "git", "gh", "tmux", "visual-studio-code", "iterm2", "sqlite",
		"node", "awscli", "uv", "jq", "ripgrep", "container-runtime", "session-manager-plugin", "gcloud-cli", "azure-cli"}
	extras := []string{"orbstack", "colima", "docker-desktop", "docker", "docker-compose", "gemini-cli", "ollama", "omlx", "opencode", "omp", "hermes-desktop"}
	all := append(append(append([]string{}, fr040...), extras...), languageEntries...)
	for _, id := range all {
		entry(t, c, id)
	}
	if len(c.Entries) != len(all) {
		t.Errorf("catalog has %d entries, want %d", len(c.Entries), len(all))
	}
	gemini := entry(t, c, "gemini-cli")
	if gemini.SupersededBy != "antigravity-cli" || len(gemini.Install) != 0 || gemini.Detect.NPMPackage != "@google/gemini-cli" ||
		!slices.Equal(gemini.Detect.Commands, []string{"gemini"}) {
		t.Errorf("gemini-cli = %+v, want detection-only, superseded by antigravity-cli", gemini)
	}
	for _, p := range []platform.Platform{{OS: "darwin"}, {OS: "linux", Display: true}, {OS: "linux", WSL: true}} {
		if a := catalog.SelectInstall(gemini, p, increment1); a.Offered || a.Available {
			t.Errorf("gemini-cli offered on %s: %+v", p.Key(), a)
		}
	}
	if _, ok := c.Entry("hermes"); ok {
		t.Error("bare hermes must not be a catalog entry")
	}

	orca := entry(t, c, "orca").Install[platform.Darwin][0]
	if orca.ID != "stablyai/orca/orca" || orca.Tap != "stablyai/orca" || orca.Trust != catalog.TrustItem || orca.Backend != catalog.BackendBrewCask {
		t.Errorf("orca step = %+v", orca)
	}
	for _, k := range []platform.Key{platform.Darwin, platform.Linux} {
		omp := entry(t, c, "omp").Install[k][0]
		if omp.ID != "can1357/tap/omp" || omp.Tap != "can1357/tap" || omp.Trust != catalog.TrustItem || omp.Backend != catalog.BackendBrewFormula {
			t.Errorf("omp %s step = %+v", k, omp)
		}
		if oc := entry(t, c, "opencode").Install[k][0]; oc.ID != "opencode" || oc.Tap != "" || oc.Backend != catalog.BackendBrewFormula {
			t.Errorf("opencode %s step = %+v", k, oc)
		}
	}
	if h := entry(t, c, "hermes-agent").Install[platform.Darwin][0]; h.ID != "hermes-agent" {
		t.Errorf("hermes step = %+v", h)
	}
	// The desktop app links its own CLI into ~/.local/bin when it starts.
	linked := "/Applications/Hermes Agent.app/Contents/Resources/agent-payload/bin/hermes"
	if got := catalog.ProvenanceOf(entry(t, c, "hermes-agent"), linked, catalog.Locations{BrewPrefix: "/opt/homebrew", Home: "/Users/j"}); got != catalog.ProvAppBundle {
		t.Errorf("provenance of the desktop app's hermes = %q, want %q", got, catalog.ProvAppBundle)
	}
	if h := entry(t, c, "hermes-desktop"); h.Install[platform.Darwin][0].ID != "hermes-desktop" || h.Install[platform.Darwin][0].Backend != catalog.BackendBrewCask ||
		!slices.Contains(h.Detect.BundleIDs, "com.nousresearch.hermes-bundled") || h.VersionPolicy != catalog.PolicyDelegate {
		t.Errorf("hermes-desktop = %+v", h)
	}
	if got := entry(t, c, "iterm2").Platforms; !slices.Equal(got, []platform.Key{platform.Darwin}) {
		t.Errorf("iterm2 platforms = %v", got)
	}
	for _, k := range []platform.Key{platform.Darwin, platform.Linux} {
		for _, s := range entry(t, c, "paperclip").Install[k] {
			if s.Backend != catalog.BackendNPM {
				t.Errorf("paperclip %s step %+v is not npm", k, s)
			}
			// Without it npm leaves empty dependency folders and the
			// server cannot start.
			if !s.LegacyPeerDeps {
				t.Errorf("paperclip %s step has no legacy_peer_deps", k)
			}
		}
	}
	signIn := []string{}
	for _, e := range c.Entries {
		if e.SignInRequired {
			signIn = append(signIn, e.ID)
		}
	}
	if !slices.Equal(signIn, []string{"claude-code", "claude-desktop", "copilot-cli", "github-copilot-app", "antigravity-cli"}) {
		t.Errorf("sign_in_required = %v", signIn)
	}
	node := entry(t, c, "node")
	if node.Install[platform.Darwin][0].ID != "node@24" || node.SatisfiesIf == nil || node.SatisfiesIf.MinVersion != "24.11" {
		t.Errorf("node = %+v", node)
	}
	if aws := entry(t, c, "awscli"); aws.RejectIf == nil || aws.RejectIf.VersionLT != "2.0" {
		t.Errorf("awscli reject_if = %+v", aws.RejectIf)
	}
	if g := entry(t, c, "container-runtime"); !g.SatisfiedByAnyPresent || !slices.Equal(g.MemberIDs(), []string{"orbstack", "colima", "docker-desktop"}) {
		t.Errorf("container-runtime = %+v", g)
	}
	colima := entry(t, c, "colima")
	if len(colima.Requires) != 2 || colima.Requires[0].Package != "docker" || colima.Requires[1].Package != "docker-compose" {
		t.Errorf("colima requires = %+v", colima.Requires)
	}
	if smp := entry(t, c, "session-manager-plugin"); len(smp.Requires) != 1 || smp.Requires[0].Package != "awscli" {
		t.Errorf("session-manager-plugin requires = %+v", smp.Requires)
	}
	if p := entry(t, c, "paperclip"); p.Service == nil || p.Requires[0].MinVersion != "24.11" {
		t.Errorf("paperclip = %+v", p)
	}
	if bid := entry(t, c, "t3-code").Detect.BundleIDs; len(bid) != 1 {
		t.Errorf("t3-code must be matched by bundle id: %v", bid)
	}
}

// Every package this catalog installs through npm requires node, which
// brings npm, and node may go next to an older copy.
func TestEmbeddedNPMPackagesRequireNode(t *testing.T) {
	c, err := Embedded("dev").Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	all := catalog.BackendSet{catalog.BackendBrewFormula: true, catalog.BackendBrewCask: true, catalog.BackendNPM: true}
	npm := 0
	for _, p := range []platform.Platform{{OS: "darwin", Arch: "arm64", Display: true}, {OS: "linux", Arch: "amd64"}, {OS: "linux", Arch: "amd64", WSL: true}} {
		for _, e := range c.Entries {
			a := catalog.SelectInstall(e, p, all)
			if a.Step == nil || a.Step.Backend != catalog.BackendNPM {
				continue
			}
			npm++
			if !slices.ContainsFunc(e.Requires, func(r catalog.Requirement) bool { return r.Package == catalog.NodePackageID }) {
				t.Errorf("%s is installed through npm but does not require node", e.ID)
			}
		}
		if a := catalog.SelectInstall(entry(t, c, "node"), p, all); a.Step == nil || !a.Step.KegOnly {
			t.Errorf("node step on %s = %+v, want keg_only", p.Key(), a.Step)
		}
	}
	if npm == 0 {
		t.Error("no npm package found")
	}
}

func TestEmbeddedCatalogNeverForces(t *testing.T) {
	raw, err := embedded.ReadFile("embedded/catalog.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(raw), "\n") {
		code, _, _ := strings.Cut(line, "#")
		if strings.Contains(code, "--force") || strings.Contains(code, "link:") || strings.Contains(code, "--overwrite") {
			t.Errorf("catalog line uses force/link: %q", line)
		}
	}
	c := loadEmbedded(t)
	for _, e := range c.Entries {
		for k, steps := range e.Install {
			for _, s := range steps {
				if s.Trust != "" && strings.Count(s.ID, "/") != 2 {
					t.Errorf("%s %s: trust on %q, which is not a full item path", e.ID, k, s.ID)
				}
			}
		}
	}
}

func TestEmbeddedAvailability(t *testing.T) {
	c := loadEmbedded(t)
	darwin := platform.Platform{OS: "darwin", Display: true}
	linux := platform.Platform{OS: "linux", Display: true}
	headless := platform.Platform{OS: "linux"}
	wsl := platform.Platform{OS: "linux", WSL: true}
	tests := []struct {
		id            string
		p             platform.Platform
		offered, avai bool
		reason        string
	}{
		{"claude-code", darwin, true, true, ""},
		{"claude-code", wsl, true, true, ""},
		{"opencode", darwin, true, true, ""},
		{"opencode", headless, true, true, ""},
		{"opencode", wsl, true, true, ""},
		{"omp", darwin, true, true, ""},
		{"omp", headless, true, true, ""},
		{"omp", wsl, true, true, ""},
		{"hermes-desktop", platform.Platform{OS: "darwin", Arch: "arm64", Display: true}, true, true, ""},
		{"hermes-desktop", platform.Platform{OS: "darwin", Arch: "amd64", Display: true}, true, false, "Apple silicon"},
		{"hermes-desktop", linux, true, false, "not installable through Homebrew"},
		{"hermes-desktop", headless, true, false, "no display"},
		{"hermes-desktop", wsl, true, false, "Windows host"},
		{"hermes-agent", platform.Platform{OS: "darwin", Arch: "arm64", Display: true}, true, true, ""},
		{"hermes-agent", platform.Platform{OS: "darwin", Arch: "amd64", Display: true}, true, true, ""},
		{"hermes-agent", headless, true, true, ""},
		{"hermes-agent", wsl, true, true, ""},
		{"paperclip", darwin, true, false, "needs the npm backend"}, // increment1 has no npm
		{"iterm2", linux, false, false, ""},
		{"claude-desktop", linux, true, false, "not installable through Homebrew"},
		{"claude-desktop", wsl, true, false, "Windows host"},
		{"github-copilot-app", wsl, true, false, "Windows host"},
		{"github-copilot-app", headless, true, false, "no display"},
		{"visual-studio-code", wsl, true, false, "Windows host"},
		{"session-manager-plugin", linux, true, false, "not installable through Homebrew"},
		{"orca", darwin, true, true, ""},
		{"orbstack", linux, false, false, ""},
		{"docker-desktop", linux, false, false, ""},
		{"docker-desktop", wsl, true, false, "Windows host"},
		{"node", linux, true, true, ""},
		{"ollama", darwin, true, true, ""},
		{"ollama", linux, true, true, ""},
		{"ollama", headless, true, true, ""},
		{"ollama", wsl, true, true, ""},
		{"omlx", platform.Platform{OS: "darwin", Arch: "arm64", Display: true}, true, true, ""},
		{"omlx", platform.Platform{OS: "darwin", Arch: "amd64", Display: true}, true, false, "Apple silicon"},
		{"omlx", linux, true, false, "not installable through Homebrew"},
		{"omlx", headless, true, false, "not installable through Homebrew"},
		{"omlx", wsl, true, false, "not installable through Homebrew"},
	}
	for _, tt := range tests {
		t.Run(tt.id+"/"+string(tt.p.Key()), func(t *testing.T) {
			got := catalog.SelectInstall(entry(t, c, tt.id), tt.p, increment1)
			if got.Offered != tt.offered || got.Available != tt.avai || !strings.Contains(got.Reason, tt.reason) {
				t.Errorf("got %+v", got)
			}
		})
	}
}

func TestEmbeddedProfiles(t *testing.T) {
	c := loadEmbedded(t)
	if got := c.ProfileNames(); !slices.Equal(got, []string{"agentic-factory", "base-dev", "dev-languages"}) {
		t.Fatalf("profiles = %v", got)
	}
	d, err := catalog.Resolve(c, []string{"agentic-factory"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	baseDev := []string{"git", "gh", "tmux", "visual-studio-code", "iterm2", "sqlite", "node", "awscli"}
	for _, id := range baseDev {
		it, ok := d.Item(id)
		from := []string{"base-dev"}
		if id == "node" { // JavaScript: also listed by dev-languages
			from = append(from, "dev-languages")
		}
		if !ok || !it.Required || !slices.Equal(it.FromProfiles, from) {
			t.Errorf("base-dev %s = %+v, %v", id, it, ok)
		}
	}
	onByDefault := []string{"claude-desktop", "claude-code", "copilot-cli", "antigravity-cli", "codex", "uv", "jq", "ripgrep", "orca", "paperclip", "hermes-agent"}
	for _, id := range onByDefault {
		if it, _ := d.Item(id); !it.Required || !it.Selected {
			t.Errorf("%s should be on by default: %+v", id, it)
		}
	}
	optional := []string{"github-copilot-app", "hermes-desktop", "container-runtime", "opencode", "omp", "ollama", "omlx", "session-manager-plugin", "gcloud-cli", "azure-cli", "t3-code"}
	for _, id := range optional {
		if it, ok := d.Item(id); !ok || it.Required || it.Selected {
			t.Errorf("%s should be optional and off: %+v", id, it)
		}
	}
	if got := len(d.SelectedIDs()); got != len(baseDev)+len(onByDefault)+len(languagesOn)+len(languageDeps) {
		t.Errorf("selected %d: %v", got, d.SelectedIDs())
	}

	with, err := catalog.Resolve(c, []string{"agentic-factory"}, []string{"gcloud-cli", "colima"})
	if err != nil {
		t.Fatal(err)
	}
	if it, _ := with.Item("gcloud-cli"); !it.Selected {
		t.Error("--with gcloud-cli did not select it")
	}
	for _, id := range []string{"colima", "docker", "docker-compose"} {
		if it, _ := with.Item(id); !it.Selected {
			t.Errorf("--with colima did not select %s", id)
		}
	}
	if _, err := catalog.Resolve(c, []string{"agentic-factory"}, []string{"container-runtime"}); err == nil ||
		!strings.Contains(err.Error(), "orbstack, colima, docker-desktop") {
		t.Errorf("--with container-runtime: %v", err)
	}
}

func writeDir(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const dirCatalog = "apiVersion: facman/v1\npackages:\n  hello:\n    kind: cli\n    detect: { commands: [hello] }\n    install:\n      darwin: [{ backend: brew-formula, id: hello }]\n      linux: [{ backend: brew-formula, id: hello }]\n"
const dirProfile = "apiVersion: facman/v1\nprofile: integration\npackages: [hello]\n"

func TestDirSource(t *testing.T) {
	dir := writeDir(t, map[string]string{"catalog.yaml": dirCatalog, "profiles/integration.yaml": dirProfile, "profiles/README.md": "ignored", "profiles/sub/x.yaml": "ignored"})
	if err := os.MkdirAll(filepath.Join(dir, "profiles", "nested.yaml"), 0o755); err != nil {
		t.Fatal(err)
	}
	src, err := Dir(dir)
	if err != nil {
		t.Fatal(err)
	}
	c, err := src.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Entries) != 1 || c.Entries[0].ID != "hello" {
		t.Errorf("entries = %+v", c.Entries)
	}
	if _, ok := c.Profiles["integration"]; !ok || len(c.Profiles) != 1 {
		t.Errorf("profiles = %v (the embedded catalog must be replaced, not merged)", c.Profiles)
	}
	abs, _ := filepath.Abs(dir)
	if !strings.HasPrefix(c.Revision, "dir:"+abs+"@") || len(c.Revision) != len("dir:"+abs+"@")+64 {
		t.Errorf("revision = %q", c.Revision)
	}
	again, _ := src.Load(context.Background())
	if again.Revision != c.Revision {
		t.Error("revision is not stable across loads")
	}
	if err := os.WriteFile(filepath.Join(dir, "profiles", "integration.yaml"), []byte(dirProfile+"description: changed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	changed, _ := src.Load(context.Background())
	if changed.Revision == c.Revision {
		t.Error("revision did not change with the files")
	}
}

func TestDirSourceErrors(t *testing.T) {
	tests := []struct {
		name     string
		files    map[string]string
		wantCode int
		want     []string
	}{
		{"missing catalog.yaml", map[string]string{"profiles/a.yaml": dirProfile}, 3, []string{"missing", "catalog.yaml"}},
		{"missing profiles dir", map[string]string{"catalog.yaml": dirCatalog}, 3, []string{"missing", "profiles"}},
		{"yaml error with position", map[string]string{"catalog.yaml": "apiVersion: facman/v1\npackages:\n  hello:\n    kind: cli\n    detekt: {}\n", "profiles/integration.yaml": dirProfile}, 3, []string{"catalog.yaml:5:5 packages.hello.detekt: unknown field"}},
		{"profile error", map[string]string{"catalog.yaml": dirCatalog, "profiles/integration.yaml": "profile: integration\nbad: 1\n"}, 3, []string{"profiles/integration.yaml:2:1 bad: unknown field"}},
		{"profile api version", map[string]string{"catalog.yaml": dirCatalog, "profiles/integration.yaml": "apiVersion: v0\nprofile: integration\n"}, 3, []string{`profiles/integration.yaml: apiVersion is "v0"`}},
		{"profile name mismatch", map[string]string{"catalog.yaml": dirCatalog, "profiles/other.yaml": dirProfile}, 3, []string{`profile is "integration", but the file is named for "other"`}},
		{"unknown id in profile", map[string]string{"catalog.yaml": dirCatalog, "profiles/integration.yaml": "apiVersion: facman/v1\nprofile: integration\npackages: [nope]\n"}, 3, []string{`unknown package "nope"`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src, err := Dir(writeDir(t, tt.files))
			if err != nil {
				t.Fatal(err)
			}
			_, err = src.Load(context.Background())
			if got := failure.ExitCode(err); got != tt.wantCode {
				t.Fatalf("exit = %d, want %d (%v)", got, tt.wantCode, err)
			}
			for _, w := range tt.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q does not contain %q", err, w)
				}
			}
		})
	}
}

func TestDirSourceMissingDir(t *testing.T) {
	src, err := Dir(filepath.Join(t.TempDir(), "nope"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = src.Load(context.Background())
	if failure.ExitCode(err) != 3 || !strings.Contains(err.Error(), "nope") {
		t.Errorf("err = %v", err)
	}
}

func TestDirSourceUnreadable(t *testing.T) {
	dir := writeDir(t, map[string]string{"catalog.yaml": dirCatalog, "profiles/integration.yaml": dirProfile})
	if err := os.Remove(filepath.Join(dir, "catalog.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "catalog.yaml"), 0o755); err != nil {
		t.Fatal(err)
	}
	src, _ := Dir(dir)
	if _, err := src.Load(context.Background()); failure.ExitCode(err) != 3 || !strings.Contains(err.Error(), "cannot read") {
		t.Errorf("err = %v", err)
	}
}

func TestDirRejectsGitURLs(t *testing.T) {
	for _, u := range []string{"https://github.com/org/catalog", "git@github.com:org/catalog.git", "ssh://git@host/x", ""} {
		_, err := Dir(u)
		if failure.ExitCode(err) != 64 {
			t.Errorf("Dir(%q) exit = %d (%v)", u, failure.ExitCode(err), err)
		}
	}
	if _, err := Dir("https://x"); !strings.Contains(err.Error(), "git catalogs arrive in a later increment") {
		t.Errorf("err = %v", err)
	}
}

func TestLoadHonoursContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Embedded("x").Load(ctx); err == nil {
		t.Error("want a context error")
	}
}

// languageEntries are the development-language entries (design §2b).
var languageEntries = []string{"native-toolchain", "java", "maven", "gradle", "kotlin", "typescript", "pnpm", "yarn",
	"eslint", "prettier", "go", "golangci-lint", "rust", "zig", "dotnet-sdk", "python", "ruff", "carbon", "cmake", "ninja",
	"clang-format", "elixir", "deno", "bun", "lua", "mise", "shellcheck", "shfmt", "psql", "sqlcmd", "mysql-client",
	"redis-cli", "mongosh"}

// languagesOn are on by default (node, JavaScript, is in base-dev), and
// languageDeps are what they and hermes-agent pull in through requires.
var (
	languagesOn  = []string{"java", "typescript", "go", "rust"}
	languageDeps = []string{"maven", "gradle", "pnpm", "eslint", "prettier", "golangci-lint", "native-toolchain", "python", "ruff"}
)

func TestEmbeddedLanguages(t *testing.T) {
	c := loadEmbedded(t)
	d, err := catalog.Resolve(c, []string{"agentic-factory"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range append([]string{"node"}, languagesOn...) {
		if it, _ := d.Item(id); !it.Required || !it.Selected || !slices.Contains(it.FromProfiles, "dev-languages") {
			t.Errorf("%s should be on by default from dev-languages: %+v", id, it)
		}
	}
	off := []string{"kotlin", "dotnet-sdk", "zig", "carbon", "cmake", "elixir", "deno", "bun", "lua", "mise", "yarn",
		"shellcheck", "shfmt", "psql", "sqlcmd", "mysql-client", "redis-cli", "mongosh"}
	for _, id := range off {
		if it, ok := d.Item(id); !ok || it.Required || it.Selected {
			t.Errorf("%s should be optional and off: %+v", id, it)
		}
	}
	// Python is off as a language but pulled in by Hermes.
	if it, _ := d.Item("python"); it.Required || !it.Selected || !slices.Equal(it.RequiredBy, []string{"hermes-agent"}) {
		t.Errorf("python = %+v, want optional, selected, needed by hermes-agent", it)
	}
	needs := map[string][]string{
		"maven": {"java"}, "gradle": {"java"}, "pnpm": {"node"}, "eslint": {"node"}, "prettier": {"node"},
		"golangci-lint": {"go"}, "native-toolchain": {"rust"}, "ruff": {"python"},
	}
	for id, by := range needs {
		if it, _ := d.Item(id); !it.Selected || !slices.Equal(it.RequiredBy, by) {
			t.Errorf("%s = %+v, want needed by %v", id, it, by)
		}
	}
	// Linters, formatters and build tools appear only with their language.
	for _, id := range []string{"ninja", "clang-format", "yarn"} {
		if it, _ := d.Item(id); it.Selected {
			t.Errorf("%s selected without its language: %+v", id, it)
		}
	}
	with, err := catalog.Resolve(c, []string{"agentic-factory"}, []string{"cmake", "kotlin", "dotnet-sdk"})
	if err != nil {
		t.Fatal(err)
	}
	for id, by := range map[string]string{"ninja": "cmake", "clang-format": "cmake", "native-toolchain": "cmake", "java": "kotlin"} {
		if it, _ := with.Item(id); !it.Selected || !slices.Contains(it.RequiredBy, by) {
			t.Errorf("--with %s: %s = %+v", by, id, it)
		}
	}

	if tc := entry(t, c, "native-toolchain"); !tc.Advisory {
		t.Error("native-toolchain must be advisory")
	}
	for _, p := range []platform.Platform{{OS: "darwin"}, {OS: "linux"}, {OS: "linux", WSL: true}} {
		if a := catalog.SelectInstall(entry(t, c, "native-toolchain"), p, increment1); !a.Unavailable() || a.Hint == "" {
			t.Errorf("native-toolchain on %s = %+v, want report-only with a hint", p.Key(), a)
		}
		if a := catalog.SelectInstall(entry(t, c, "carbon"), p, increment1); !a.Unavailable() || !strings.Contains(a.Hint, "experimental") {
			t.Errorf("carbon on %s = %+v, want report-only, marked experimental", p.Key(), a)
		}
	}
	steps := map[string][2]string{ // id -> darwin, linux install ids
		"java": {"temurin@25", "openjdk@25"}, "typescript": {"typescript", "typescript"}, "dotnet-sdk": {"dotnet-sdk", "dotnet"},
		"python": {"python@3.14", "python@3.14"}, "psql": {"libpq", "libpq"}, "redis-cli": {"redis", "redis"},
	}
	for id, want := range steps {
		e := entry(t, c, id)
		if got := [2]string{e.Install[platform.Darwin][0].ID, e.Install[platform.Linux][0].ID}; got != want {
			t.Errorf("%s installs %v, want %v", id, got, want)
		}
	}
	if j := entry(t, c, "java").Install[platform.Darwin][0]; j.Backend != catalog.BackendBrewCask {
		t.Errorf("java on darwin = %+v, want the temurin cask", j)
	}
	if ts := entry(t, c, "typescript"); ts.RejectIf == nil || ts.RejectIf.VersionLT != "7.0" {
		t.Errorf("typescript reject_if = %+v, want below 7.0 rejected", ts.RejectIf)
	}
	if _, ok := c.Entry("goose"); ok {
		t.Error("goose is installed through mise, not a catalog entry")
	}
}

// TestEmbeddedLLMHosts covers the local LLM hosts (design §2c).
func TestEmbeddedLLMHosts(t *testing.T) {
	c := loadEmbedded(t)
	ollama, omlx := entry(t, c, "ollama"), entry(t, c, "omlx")
	for _, e := range []catalog.Entry{ollama, omlx} {
		if e.Category != catalog.CategoryLLMHost {
			t.Errorf("%s category = %q, want %q", e.ID, e.Category, catalog.CategoryLLMHost)
		}
	}
	for k, id := range map[platform.Key]string{platform.Darwin: "ollama-app", platform.Linux: "ollama-binary"} {
		if s := ollama.Install[k]; len(s) != 1 || s[0].Backend != catalog.BackendBrewCask || s[0].ID != id {
			t.Errorf("ollama %s = %+v, want cask %s", k, s, id)
		}
	}
	if s := omlx.Install[platform.Darwin]; len(s) != 1 || s[0].Backend != catalog.BackendBrewCask || s[0].ID != "omlx" {
		t.Errorf("omlx install = %+v", omlx.Install)
	}
	if !slices.Equal(omlx.Arch, []string{"arm64"}) {
		t.Errorf("omlx arch = %v", omlx.Arch)
	}
	// Both can be picked together: they are not a choice group.
	d, err := catalog.Resolve(c, []string{"agentic-factory"}, []string{"ollama", "omlx"})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"ollama", "omlx"} {
		if it, _ := d.Item(id); !it.Selected {
			t.Errorf("--with %s did not select it", id)
		}
	}
	// The probe must read the version with the server stopped or running.
	re := regexp.MustCompile(ollama.Detect.Version.Regex)
	for _, out := range []string{"ollama version is 0.40.26\n", "Warning: could not connect to a running Ollama instance\nWarning: client version is 0.40.26\n"} {
		if m := re.FindStringSubmatch(out); len(m) != 2 || m[1] != "0.40.26" {
			t.Errorf("version of %q = %v", out, m)
		}
	}
}
