package releaseretry

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeGh stands in for gh. $FAKE_DIR/attempts holds one line per attempt,
// "<conclusion> <jobs that got a runner>"; $FAKE_DIR/current is the attempt the
// run is on. A re-run moves to the next line. FAKE_HUMAN_RERUN makes the first
// wait end with someone else's re-run, and FAKE_FLAKY fails the first request.
const fakeGh = `#!/bin/bash
echo "gh $*" >> "$FAKE_DIR/log"
n=$(cat "$FAKE_DIR/current")
if [ -n "$FAKE_FLAKY" ] && [ ! -e "$FAKE_DIR/flaked" ]; then touch "$FAKE_DIR/flaked"; echo "HTTP 502" >&2; exit 1; fi
line=$(sed -n "${n}p" "$FAKE_DIR/attempts")
case "$*" in
*"-X POST"*"/rerun")
  if [ -n "$FAKE_REFUSE" ]; then echo "HTTP 403" >&2; exit 1; fi
  echo $((n + 1)) > "$FAKE_DIR/current" ;;
*"/jobs "*) echo "${line#* }" ;;
*)
  # Each attempt is seen queued once before it completes.
  if [ ! -e "$FAKE_DIR/seen$n" ]; then touch "$FAKE_DIR/seen$n"; echo "$FAKE_PATH queued none $n"; exit; fi
  echo "$FAKE_PATH completed ${line% *} $n" ;;
esac
`

const fakeSleep = `#!/bin/bash
echo "sleep $1" >> "$FAKE_DIR/log"
if [ -n "$FAKE_HUMAN_RERUN" ] && [ "$1" = 300 ]; then echo 2 > "$FAKE_DIR/current"; fi
`

func TestRetry(t *testing.T) {
	const release = ".github/workflows/release.yml"
	noRunner := "failure 0"
	tests := []struct {
		name      string
		args      []string
		attempts  []string
		path      string
		env       []string
		wantErr   string // empty: success expected
		wantOut   string
		wantRerun int
		wantWaits string // the sleeps longer than a poll, in seconds
	}{
		{name: "already succeeded", attempts: []string{"success 1"}, wantOut: "attempt 1 succeeded"},
		{name: "second try gets a runner", attempts: []string{noRunner, noRunner, "success 1"}, wantOut: "attempt 3 succeeded", wantRerun: 2, wantWaits: "300 600"},
		{name: "waits grow, then it gives up", attempts: []string{noRunner, noRunner, noRunner, noRunner, noRunner, noRunner}, wantErr: "no macOS runner after 5 retries", wantRerun: 5, wantWaits: "300 600 1200 2400 3600"},
		{name: "waits can be set", attempts: []string{noRunner, "success 1"}, env: []string{"RETRY_WAITS=0 5"}, wantOut: "attempt 2 succeeded", wantRerun: 1},
		{name: "a failure on a runner is not retried", attempts: []string{"failure 1"}, wantErr: "failed on a runner"},
		{name: "a retry that fails on a runner stops", attempts: []string{noRunner, "failure 1"}, wantErr: "attempt 2 failed on a runner", wantRerun: 1, wantWaits: "300"},
		{name: "a cancelled release is not retried", attempts: []string{"cancelled 0"}, wantErr: "ended as cancelled"},
		{name: "someone else re-ran it", attempts: []string{noRunner, "success 1"}, env: []string{"FAKE_HUMAN_RERUN=1"}, wantOut: "attempt 2 succeeded", wantWaits: "300"},
		{name: "one lost request", attempts: []string{"success 1"}, env: []string{"FAKE_FLAKY=1"}, wantOut: "attempt 1 succeeded"},
		{name: "re-run refused", attempts: []string{noRunner}, env: []string{"FAKE_REFUSE=1"}, wantErr: "refused to re-run", wantRerun: 1, wantWaits: "300"},
		{name: "not a release", attempts: []string{noRunner}, path: ".github/workflows/ci.yml", wantErr: "is not a release"},
		{name: "bad run id", args: []string{"12/../3"}, wantErr: "invalid run id"},
		{name: "missing run id", args: []string{}, wantErr: "usage:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			for name, content := range map[string]string{
				"gh": fakeGh, "sleep": fakeSleep, "current": "1\n", "log": "",
				"attempts": strings.Join(tt.attempts, "\n") + "\n",
			} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o755); err != nil { //nolint:gosec // the fakes must be executable
					t.Fatal(err)
				}
			}
			args, path := tt.args, tt.path
			if args == nil {
				args = []string{"123"}
			}
			if path == "" {
				path = release
			}
			cmd := exec.Command("bash", append([]string{"retry.sh"}, args...)...) //nolint:gosec // fixed script, test-controlled arguments
			cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "FAKE_DIR="+dir, "FAKE_PATH="+path, "GITHUB_REPOSITORY=o/r")
			cmd.Env = append(cmd.Env, tt.env...)
			output, err := cmd.CombinedOutput()
			if tt.wantErr == "" && err != nil {
				t.Fatalf("retry.sh: %v\n%s", err, output)
			}
			if tt.wantErr != "" && err == nil {
				t.Fatalf("retry.sh succeeded, want a failure containing %q\n%s", tt.wantErr, output)
			}
			if want := tt.wantErr + tt.wantOut; !strings.Contains(string(output), want) {
				t.Errorf("output %q does not contain %q", output, want)
			}

			log, err := os.ReadFile(filepath.Join(dir, "log")) //nolint:gosec // path under t.TempDir
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Count(string(log), "gh api -X POST repos/o/r/actions/runs/123/rerun\n"); got != tt.wantRerun {
				t.Errorf("%d re-runs, want %d\n%s", got, tt.wantRerun, log)
			}
			var waits []string
			for _, line := range strings.Split(string(log), "\n") {
				if s, ok := strings.CutPrefix(line, "sleep "); ok && len(s) > 2 {
					waits = append(waits, s)
				}
			}
			if got := strings.Join(waits, " "); got != tt.wantWaits {
				t.Errorf("waits %q, want %q", got, tt.wantWaits)
			}
		})
	}
}
