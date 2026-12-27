// Command doccheck checks that the docs keep up with the repo (review
// FR-015, FR-018): every .PHONY target of the Makefile has a row in
// AGENTS.md's Commands table, and every user guide for a later increment
// says so within its first three lines. It also checks that the install docs
// name no facman release number, which would go stale with the next tag. Run it from the repository root
// (make doccheck); it exits 1 naming each problem.
package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"
	"strings"
)

// FutureGuides are the user guides of features that arrive after
// Increment 1. Remove a guide from the list when its feature ships.
var FutureGuides = []string{
	"user-docs/configuration-list.md",
	"user-docs/hermes-setup.md",
	"user-docs/orca-setup.md",
	"user-docs/paperclip-setup.md",
	"user-docs/t3-setup.md",
	"user-docs/templates-and-validation.md",
}

// releaseDocs are the files that tell users how to download a release.
var releaseDocs = []string{"README.md", "user-docs/*.md", "scripts/install/*.md", "scripts/install/*.sh", "scripts/dmg/*.md", "scripts/dmg/*.txt"}

var (
	phonyRe  = regexp.MustCompile(`(?m)^\.PHONY:(.*)$`)
	statusRe = regexp.MustCompile(`\*\*Status: planned for Increment \d+\.\*\*.*exits? 64 until then`)
	// releaseRe matches a fixed facman release where a reader would copy it:
	// the installer's option and variable, a VERSION= line, an archive name, a
	// download link or a tag. "From v1.4.0 on" is history, and stays true.
	releaseRe = regexp.MustCompile("(?:install\\.sh .*--version[ =]|-- --version[ =]|\\bFACMAN_VERSION=|\\bVERSION=|\\bfacman_|/releases/download/|\\btag `)[\"']?v?\\d+\\.\\d+")
)

func main() {
	problems, err := check(os.DirFS("."))
	if err != nil {
		fmt.Fprintln(os.Stderr, "doccheck:", err)
		os.Exit(2)
	}
	os.Exit(report(os.Stdout, problems))
}

func report(w io.Writer, problems []string) int {
	for _, p := range problems {
		_, _ = fmt.Fprintln(w, p)
	}
	if len(problems) > 0 {
		_, _ = fmt.Fprintf(w, "doccheck: %d problem(s)\n", len(problems))
		return 1
	}
	return 0
}

// check reads the Makefile, AGENTS.md, the future guides and the install
// docs from fsys.
func check(fsys fs.FS) ([]string, error) {
	mk, err := fs.ReadFile(fsys, "Makefile")
	if err != nil {
		return nil, fmt.Errorf("reading the Makefile: %w", err)
	}
	agents, err := fs.ReadFile(fsys, "AGENTS.md")
	if err != nil {
		return nil, fmt.Errorf("reading AGENTS.md: %w", err)
	}
	problems := commandProblems(string(mk), commandsTable(string(agents)))
	for _, g := range FutureGuides {
		b, err := fs.ReadFile(fsys, g)
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", g, err)
		}
		if p := statusProblem(g, string(b)); p != "" {
			problems = append(problems, p)
		}
	}
	for _, name := range []string{"README.md", "scripts/install/install.sh"} {
		if _, err := fs.Stat(fsys, name); err != nil {
			return nil, fmt.Errorf("reading %s: %w", name, err)
		}
	}
	for _, pattern := range releaseDocs {
		names, err := fs.Glob(fsys, pattern)
		if err != nil {
			return nil, fmt.Errorf("listing %s: %w", pattern, err)
		}
		for _, name := range names {
			b, err := fs.ReadFile(fsys, name)
			if err != nil {
				return nil, fmt.Errorf("reading %s: %w", name, err)
			}
			problems = append(problems, releaseProblems(name, string(b))...)
		}
	}
	return problems, nil
}

// releaseProblems names every line of text that has a fixed facman release.
func releaseProblems(name, text string) []string {
	var problems []string
	for i, line := range strings.Split(text, "\n") {
		if m := releaseRe.FindString(line); m != "" {
			problems = append(problems, fmt.Sprintf("%s:%d: %q names a fixed facman release, which goes stale with the next tag; use X.Y.Z or look up the latest", name, i+1, m))
		}
	}
	return problems
}

// commandsTable returns the text of AGENTS.md's "## Commands" section.
func commandsTable(agents string) string {
	_, rest, ok := strings.Cut(agents, "\n## Commands\n")
	if !ok {
		return ""
	}
	if end := strings.Index(rest, "\n## "); end >= 0 {
		rest = rest[:end]
	}
	return rest
}

// commandProblems names every .PHONY target without a "| `make <t>`" row.
func commandProblems(makefile, table string) []string {
	var problems []string
	for _, m := range phonyRe.FindAllStringSubmatch(makefile, -1) {
		for _, t := range strings.Fields(m[1]) {
			if !strings.Contains(table, "| `make "+t+"`") && !strings.Contains(table, "| `make "+t+" ") {
				problems = append(problems, fmt.Sprintf("AGENTS.md: the Commands table has no row for make %s (FR-015)", t))
			}
		}
	}
	if len(problems) == 0 && !phonyRe.MatchString(makefile) {
		problems = append(problems, "Makefile: no .PHONY line")
	}
	return problems
}

// statusProblem checks a future guide's first three lines.
func statusProblem(name, text string) string {
	lines := strings.SplitN(text, "\n", 4)
	if len(lines) > 3 {
		lines = lines[:3]
	}
	if !statusRe.MatchString(strings.Join(lines, "\n")) {
		return fmt.Sprintf("%s: no status note in the first three lines (\"**Status: planned for Increment N.** ... exit(s) 64 until then\", FR-018)", name)
	}
	return ""
}
