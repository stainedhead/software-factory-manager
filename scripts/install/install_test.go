// Package install holds the tests for install.sh, the curl installer. The
// tests serve a fake GitHub release over HTTP and run the script against it
// with fake uname and sysctl commands, so every OS and CPU mapping runs on any
// machine.
package install

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const testVersion = "9.8.7"

// release is a fake GitHub release: archives by file name, and a checksums.txt.
type release struct {
	files map[string][]byte
}

func newRelease(t *testing.T) *release {
	t.Helper()
	r := &release{files: map[string][]byte{}}
	var sums strings.Builder
	for _, osName := range []string{"darwin", "linux"} {
		for _, arch := range []string{"amd64", "arm64"} {
			name := fmt.Sprintf("facman_%s_%s_%s.tar.gz", testVersion, osName, arch)
			data := archive(t, fmt.Sprintf("#!/bin/sh\necho facman %s %s/%s\n", testVersion, osName, arch))
			r.files[name] = data
			sum := sha256.Sum256(data)
			fmt.Fprintf(&sums, "%s  %s\n", hex.EncodeToString(sum[:]), name)
		}
	}
	r.files["checksums.txt"] = []byte(sums.String())
	return r
}

// archive builds a tar.gz holding one executable named facman.
func archive(t *testing.T, script string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{Name: "facman", Mode: 0o755, Size: int64(len(script))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(script)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// serve mimics github.com/<repo>/releases: /latest redirects to the tag page
// and /download/v<version>/<file> serves the assets.
func (r *release) serve(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch {
		case req.URL.Path == "/latest":
			http.Redirect(w, req, "/tag/v"+testVersion, http.StatusFound)
		case req.URL.Path == "/tag/v"+testVersion:
			_, _ = w.Write([]byte("release page"))
		case strings.HasPrefix(req.URL.Path, "/download/v"+testVersion+"/"):
			data, ok := r.files[strings.TrimPrefix(req.URL.Path, "/download/v"+testVersion+"/")]
			if !ok {
				http.NotFound(w, req)
				return
			}
			_, _ = w.Write(data)
		default:
			http.NotFound(w, req)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

// fakeBin writes uname and sysctl stubs that report the given machine.
func fakeBin(t *testing.T, kernel, machine, arm64Capable string) string {
	t.Helper()
	dir := t.TempDir()
	stubs := map[string]string{
		"uname":  fmt.Sprintf("#!/bin/sh\ncase \"$1\" in -s) echo %s ;; -m) echo %s ;; esac\n", kernel, machine),
		"sysctl": fmt.Sprintf("#!/bin/sh\necho %s\n", arm64Capable),
	}
	for name, body := range stubs {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

type run struct {
	out string
	err error
}

func runScript(t *testing.T, srvURL, bin string, env []string, args ...string) run {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not available")
	}
	cmd := exec.Command(bash, append([]string{"install.sh"}, args...)...)
	cmd.Env = append([]string{
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + t.TempDir(),
		"TMPDIR=" + t.TempDir(),
		"FACMAN_RELEASES_URL=" + srvURL,
	}, env...)
	out, err := cmd.CombinedOutput()
	return run{out: string(out), err: err}
}

func TestInstallPicksTheMatchingArchive(t *testing.T) {
	srv := newRelease(t).serve(t)
	tests := []struct {
		name, kernel, machine, arm64Capable, want string
	}{
		{"macOS Apple silicon", "Darwin", "arm64", "1", "darwin/arm64"},
		{"macOS Intel", "Darwin", "x86_64", "0", "darwin/amd64"},
		{"macOS under Rosetta 2 gets the native build", "Darwin", "x86_64", "1", "darwin/arm64"},
		{"Linux x86-64", "Linux", "x86_64", "0", "linux/amd64"},
		{"Linux ARM64", "Linux", "aarch64", "0", "linux/arm64"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "bin")
			r := runScript(t, srv.URL, fakeBin(t, tt.kernel, tt.machine, tt.arm64Capable), nil, "--dir", dir)
			if r.err != nil {
				t.Fatalf("install failed: %v\n%s", r.err, r.out)
			}
			got, err := exec.Command(filepath.Join(dir, "facman")).Output()
			if err != nil {
				t.Fatalf("running the installed facman: %v", err)
			}
			if want := fmt.Sprintf("facman %s %s\n", testVersion, tt.want); string(got) != want {
				t.Errorf("installed %q, want %q", got, want)
			}
			if !strings.Contains(r.out, "checksum verified") {
				t.Errorf("output does not report the checksum check:\n%s", r.out)
			}
		})
	}
}

func TestInstallOptions(t *testing.T) {
	srv := newRelease(t).serve(t)
	bin := fakeBin(t, "Linux", "x86_64", "0")
	tests := []struct {
		name string
		env  []string
		args []string
	}{
		{"explicit version with a leading v", nil, []string{"--version", "v" + testVersion}},
		{"version and dir from the environment", []string{"FACMAN_VERSION=" + testVersion}, nil},
		{"--opt=value form", nil, []string{"--version=" + testVersion}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "bin")
			env := append([]string{"FACMAN_INSTALL_DIR=" + dir}, tt.env...)
			r := runScript(t, srv.URL, bin, env, tt.args...)
			if r.err != nil {
				t.Fatalf("install failed: %v\n%s", r.err, r.out)
			}
			if _, err := os.Stat(filepath.Join(dir, "facman")); err != nil {
				t.Errorf("facman not installed in %s: %v", dir, err)
			}
		})
	}
}

func TestInstallDefaultsToLocalBin(t *testing.T) {
	srv := newRelease(t).serve(t)
	home := t.TempDir()
	r := runScript(t, srv.URL, fakeBin(t, "Linux", "x86_64", "0"), []string{"HOME=" + home})
	if r.err != nil {
		t.Fatalf("install failed: %v\n%s", r.err, r.out)
	}
	if _, err := os.Stat(filepath.Join(home, ".local", "bin", "facman")); err != nil {
		t.Errorf("facman not in ~/.local/bin: %v", err)
	}
	if !strings.Contains(r.out, "is not on your PATH") {
		t.Errorf("no PATH hint for ~/.local/bin:\n%s", r.out)
	}
}

func TestInstallRefusesBadInput(t *testing.T) {
	rel := newRelease(t)
	tampered := fmt.Sprintf("facman_%s_linux_amd64.tar.gz", testVersion)
	rel.files[tampered] = archive(t, "#!/bin/sh\necho tampered\n")
	srv := rel.serve(t)

	tests := []struct {
		name, kernel, machine string
		args                  []string
		want                  string
	}{
		{"checksum mismatch", "Linux", "x86_64", nil, "checksum mismatch"},
		{"unsupported OS", "FreeBSD", "x86_64", nil, "unsupported OS"},
		{"unsupported CPU", "Linux", "riscv64", nil, "unsupported CPU"},
		{"missing release", "Linux", "aarch64", []string{"--version", "0.0.1"}, "download failed"},
		{"invalid version", "Linux", "aarch64", []string{"--version", "1.0;rm"}, "invalid version"},
		{"unknown option", "Linux", "aarch64", []string{"--force"}, "unknown option"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "bin")
			args := append([]string{"--dir", dir}, tt.args...)
			r := runScript(t, srv.URL, fakeBin(t, tt.kernel, tt.machine, "0"), nil, args...)
			if r.err == nil {
				t.Fatalf("install succeeded, want failure:\n%s", r.out)
			}
			if !strings.Contains(r.out, tt.want) {
				t.Errorf("output does not mention %q:\n%s", tt.want, r.out)
			}
			if _, err := os.Stat(filepath.Join(dir, "facman")); err == nil {
				t.Error("facman was installed despite the failure")
			}
		})
	}
}

func TestInstallNeedsSudoForUnwritableDir(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write to any directory")
	}
	srv := newRelease(t).serve(t)
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	r := runScript(t, srv.URL, fakeBin(t, "Linux", "x86_64", "0"), nil, "--dir", dir)
	if r.err == nil {
		t.Fatalf("install succeeded in an unwritable directory without --sudo:\n%s", r.out)
	}
	if !strings.Contains(r.out, "Re-run with --sudo") {
		t.Errorf("no --sudo hint:\n%s", r.out)
	}
}

func TestInstallHelp(t *testing.T) {
	r := runScript(t, "http://unused.invalid", fakeBin(t, "Linux", "x86_64", "0"), nil, "--help")
	if r.err != nil {
		t.Fatalf("--help failed: %v\n%s", r.err, r.out)
	}
	for _, want := range []string{"--version", "--dir", "--sudo"} {
		if !strings.Contains(r.out, want) {
			t.Errorf("--help does not mention %s:\n%s", want, r.out)
		}
	}
}
