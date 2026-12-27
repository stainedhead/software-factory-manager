package dmg

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeHdiutil stands in for hdiutil: an "image" is a tar of the source folder.
// FAKE_CREATE_FAILS makes that many create calls fail; FAKE_CORRUPT changes the
// binary on attach. Every call is appended to $FAKE_LOG.
const fakeHdiutil = `#!/bin/bash
echo "$*" >> "$FAKE_LOG"
image=${@: -1}
case $1 in
create)
  if [ "$(grep -c '^create' "$FAKE_LOG")" -le "${FAKE_CREATE_FAILS:-0}" ]; then exit 1; fi
  while [ $# -gt 0 ]; do [ "$1" = -srcfolder ] && src=$2; shift; done
  tar -cf "$image" -C "$src" . ;;
attach)
  while [ $# -gt 0 ]; do [ "$1" = -mountpoint ] && mnt=$2; shift; done
  tar -xf "$image" -C "$mnt"
  if [ -n "$FAKE_CORRUPT" ]; then echo corrupt >> "$mnt/facman"; fi ;;
esac
`

func writeExec(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil { //nolint:gosec // the fakes must be executable
		t.Fatal(err)
	}
}

func TestBuild(t *testing.T) {
	tests := []struct {
		name      string
		args      []string // os, arch
		machine   string   // uname -m
		lipo      string   // architecture lipo reports
		env       []string
		binary    string // body of the fake facman
		noBinary  bool
		wantImage string // empty: no usable image expected
		wantErr   string // empty: success expected
		wantLog   string // a line hdiutil must have been called with
	}{
		{name: "apple silicon", args: []string{"darwin", "arm64"}, machine: "arm64", lipo: "arm64", wantImage: "facman-macos-apple-silicon.dmg", wantLog: "-volname facman-1.4.1 "},
		{name: "intel, cross-built", args: []string{"darwin", "amd64"}, machine: "arm64", lipo: "x86_64", binary: "exit 1", wantImage: "facman-macos-intel.dmg", wantLog: "detach"},
		{name: "older binary", args: []string{"darwin", "arm64"}, machine: "arm64", lipo: "arm64", binary: "echo 'facman 1.4.0 (test)'", wantErr: "want version 1.4.1"},
		{name: "linux is ignored", args: []string{"linux", "amd64"}},
		{name: "create is retried", args: []string{"darwin", "arm64"}, machine: "arm64", lipo: "arm64", env: []string{"FAKE_CREATE_FAILS=1"}, wantImage: "facman-macos-apple-silicon.dmg"},
		{name: "create keeps failing", args: []string{"darwin", "arm64"}, env: []string{"FAKE_CREATE_FAILS=3"}, wantErr: "hdiutil create failed"},
		{name: "wrong architecture", args: []string{"darwin", "amd64"}, machine: "arm64", lipo: "arm64", wantErr: "built for arm64, want x86_64"},
		{name: "damaged image", args: []string{"darwin", "arm64"}, machine: "arm64", lipo: "arm64", env: []string{"FAKE_CORRUPT=1"}, wantErr: "facman is missing or differs"},
		{name: "binary does not run", args: []string{"darwin", "arm64"}, machine: "arm64", lipo: "arm64", binary: "exit 1", wantErr: "does not run"},
		{name: "unknown architecture", args: []string{"darwin", "386"}, wantErr: "unsupported architecture"},
		{name: "missing binary", args: []string{"darwin", "arm64"}, noBinary: true, wantErr: "binary not found"},
		{name: "missing arguments", args: nil, wantErr: "usage:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			fakes, out := filepath.Join(dir, "fakes"), filepath.Join(dir, "out dir")
			if err := os.Mkdir(fakes, 0o750); err != nil {
				t.Fatal(err)
			}
			writeExec(t, filepath.Join(fakes, "hdiutil"), fakeHdiutil)
			writeExec(t, filepath.Join(fakes, "lipo"), "#!/bin/sh\necho "+tt.lipo+"\n")
			writeExec(t, filepath.Join(fakes, "uname"), "#!/bin/sh\necho "+tt.machine+"\n")
			writeExec(t, filepath.Join(fakes, "sleep"), "#!/bin/sh\n")
			binary, log := filepath.Join(dir, "facman"), filepath.Join(dir, "log")
			if !tt.noBinary {
				body := tt.binary
				if body == "" {
					body = "echo 'facman 1.4.1 (test)'"
				}
				writeExec(t, binary, "#!/bin/sh\n"+body+"\n")
			}

			args := []string{"build.sh"}
			if tt.args != nil {
				args = append(args, tt.args[0], tt.args[1], binary, out, "1.4.1")
			}
			cmd := exec.Command("bash", args...) //nolint:gosec // fixed script, test-controlled arguments
			cmd.Env = append(os.Environ(), "PATH="+fakes+":"+os.Getenv("PATH"), "FAKE_LOG="+log)
			cmd.Env = append(cmd.Env, tt.env...)
			output, err := cmd.CombinedOutput()

			if tt.wantErr != "" {
				if err == nil || !strings.Contains(string(output), tt.wantErr) {
					t.Fatalf("err = %v, output %q; want a failure containing %q", err, output, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("build.sh: %v\n%s", err, output)
			}
			if tt.wantImage == "" {
				if _, err := os.Stat(out); !os.IsNotExist(err) {
					t.Errorf("output folder created for an ignored target (stat: %v)", err)
				}
				return
			}
			if _, err := os.Stat(filepath.Join(out, tt.wantImage)); err != nil {
				t.Error(err)
			}
			calls, err := os.ReadFile(log) //nolint:gosec // path under t.TempDir
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(calls), tt.wantLog) {
				t.Errorf("hdiutil calls %q do not contain %q", calls, tt.wantLog)
			}
			// The fake image is a tar, so the install steps inside it can be read back.
			steps, err := exec.Command("tar", "-xOf", filepath.Join(out, tt.wantImage), "./INSTALL.txt").Output() //nolint:gosec // path under t.TempDir
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(steps), "cp /Volumes/facman-1.4.1/facman ") || strings.Contains(string(steps), "@VERSION@") {
				t.Errorf("INSTALL.txt does not name the image's own volume:\n%s", steps)
			}
		})
	}
}
