package versioncheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// buildStamped builds a small program the way GoReleaser builds facman, for a
// platform that is never the test machine's, and returns its path.
func buildStamped(t *testing.T, dir, name, ldflags string) string {
	t.Helper()
	out := filepath.Join(dir, name)
	cmd := exec.Command("go", "build", "-ldflags", ldflags, "-o", out, ".") //nolint:gosec // test-controlled arguments
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=freebsd", "GOARCH=amd64", "GOFLAGS=", "GOWORK=off")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, output)
	}
	return out
}

func TestCheck(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":  "module example.com/stamped\n\ngo 1.27\n",
		"main.go": "package main\n\nvar version = \"dev\"\n\nfunc main() { println(version) }\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	stamped := buildStamped(t, dir, "stamped", "-s -w -X main.version=1.4.0")
	unstamped := buildStamped(t, dir, "unstamped", "-s -w")

	tests := []struct {
		name    string
		args    []string
		refType string
		refName string
		wantErr string // empty: success expected
	}{
		{name: "matches", args: []string{stamped, "1.4.0"}},
		{name: "leading v", args: []string{stamped, "v1.4.0"}},
		{name: "matches the pushed tag", args: []string{stamped, "1.4.0"}, refType: "tag", refName: "v1.4.0"},
		{name: "branch builds have no tag to match", args: []string{stamped, "1.4.0"}, refType: "branch", refName: "main"},
		{name: "older binary", args: []string{stamped, "1.4.1"}, wantErr: "is stamped 1.4.0, want 1.4.1"},
		{name: "prefix is not a match", args: []string{stamped, "1.4"}, wantErr: "is stamped 1.4.0, want 1.4"},
		{name: "other tag pushed", args: []string{stamped, "1.4.0"}, refType: "tag", refName: "v1.4.1", wantErr: "the pushed tag is v1.4.1"},
		{name: "no stamp", args: []string{unstamped, "1.4.0"}, wantErr: "is stamped with no version"},
		{name: "not a Go binary", args: []string{filepath.Join(dir, "go.mod"), "1.4.0"}, wantErr: "versioncheck:"},
		{name: "missing binary", args: []string{filepath.Join(dir, "none"), "1.4.0"}, wantErr: "binary not found"},
		{name: "empty version", args: []string{stamped, ""}, wantErr: "empty version"},
		{name: "missing arguments", wantErr: "usage:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cmd := exec.Command("bash", append([]string{"check.sh"}, tt.args...)...) //nolint:gosec // fixed script, test-controlled arguments
			cmd.Env = append(os.Environ(), "GITHUB_REF_TYPE="+tt.refType, "GITHUB_REF_NAME="+tt.refName)
			output, err := cmd.CombinedOutput()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("check.sh: %v\n%s", err, output)
				}
				return
			}
			if err == nil || !strings.Contains(string(output), tt.wantErr) {
				t.Fatalf("err = %v, output %q; want a failure containing %q", err, output, tt.wantErr)
			}
		})
	}
}
