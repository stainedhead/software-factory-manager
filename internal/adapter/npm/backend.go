// Package npm is the npm install backend: global installs of registry
// packages that have no Homebrew path (Paperclip). npm itself comes from the
// catalog's node entry, which every npm-installed package requires.
package npm

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/stainedhead/software-factory-manager/internal/domain/catalog"
	"github.com/stainedhead/software-factory-manager/internal/domain/plan"
	"github.com/stainedhead/software-factory-manager/internal/usecase/conflicts"
	"github.com/stainedhead/software-factory-manager/internal/usecase/planning"
)

// Backend is the npm install backend. It runs nothing itself: it only builds
// the commands a plan shows and execute runs.
type Backend struct {
	prefix func() string
}

var (
	_ planning.Backend  = (*Backend)(nil)
	_ conflicts.Backend = (*Backend)(nil)
)

// New returns the npm backend. prefix returns the global prefix the install
// will write to ("" when it is not known yet): it is read on every call,
// because it changes when facman installs Homebrew or Node.js.
func New(prefix func() string) *Backend { return &Backend{prefix: prefix} }

// ID names the backend.
func (*Backend) ID() catalog.BackendID { return catalog.BackendNPM }

// Available reports whether the global prefix is known.
func (b *Backend) Available(context.Context) bool { return b.prefix() != "" }

// Capabilities says npm installs never use sudo.
func (*Backend) Capabilities() planning.Caps { return planning.Caps{} }

// InstallActions returns one action: npm install -g of step's package.
func (b *Backend) InstallActions(_ context.Context, entry catalog.Entry, step catalog.InstallStep) ([]plan.Action, error) {
	if step.Backend != catalog.BackendNPM {
		return nil, fmt.Errorf("backend npm cannot install a %s step", step.Backend)
	}
	return []plan.Action{{Kind: plan.ActionInstall, PackageID: entry.ID,
		Commands: []plan.Command{{Argv: conflicts.InstallArgv(step), Mutating: true}}}}, nil
}

// LinkPaths returns each detect.commands name under {prefix}/bin, where npm
// links a global package's programs, or nothing when the prefix is not known.
func (b *Backend) LinkPaths(_ context.Context, entry catalog.Entry, _ catalog.InstallStep) ([]string, error) {
	prefix := b.prefix()
	if prefix == "" {
		return nil, nil
	}
	var out []string
	for _, c := range entry.Detect.Commands {
		out = append(out, filepath.Join(prefix, "bin", c))
	}
	return out, nil
}

// TapState reports true: npm packages have no tap.
func (*Backend) TapState(context.Context, catalog.InstallStep) (tapped, trusted bool, err error) {
	return true, true, nil
}
