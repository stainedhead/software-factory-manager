package planning

import (
	"fmt"

	"github.com/stainedhead/software-factory-manager/internal/domain/catalog"
	"github.com/stainedhead/software-factory-manager/internal/domain/ownership"
	"github.com/stainedhead/software-factory-manager/internal/domain/plan"
	"github.com/stainedhead/software-factory-manager/internal/domain/platform"
	"github.com/stainedhead/software-factory-manager/internal/domain/version"
)

// shortfall says why what is installed now does not meet the requirements
// of e, installed by step: a required package that is present but older
// than its min_version or, for an npm step, an npm that cannot be used. It
// returns the package that is short and the reason, or "" and "". A package
// that is absent is not a shortfall: the plan installs it first.
func shortfall(in Input, e catalog.Entry, step catalog.InstallStep) (dep, reason string) {
	for _, r := range e.Requires {
		st := in.Statuses[r.Package]
		if r.MinVersion == "" || !st.Present() || version.Satisfies(st.Winner.Version, r.MinVersion) {
			continue
		}
		have := st.Winner.Version
		if have == "" {
			have = "of unknown version"
		}
		return r.Package, fmt.Sprintf("the installed %s %s (%s) is older than the %s it needs", r.Package, have, st.Winner.Provenance, r.MinVersion)
	}
	if step.Backend == catalog.BackendNPM && in.NPMProblem != "" && (in.Statuses[catalog.NodePackageID].Present() || !requires(e, catalog.NodePackageID)) {
		return catalog.NodePackageID, in.NPMProblem
	}
	return "", ""
}

func requires(e catalog.Entry, id string) bool {
	for _, r := range e.Requires {
		if r.Package == id {
			return true
		}
	}
	return false
}

// sideBySide returns the present packages to install again next to the copy
// that is there, with the reason: a package about to be installed cannot use
// that copy, and the catalog's own step is a keg-only formula, which changes
// nothing about it. In practice this is node@24 next to an older Node.js.
func (s *Service) sideBySide(in Input, order []string, implemented catalog.BackendSet) map[string]string {
	out := map[string]string{}
	for _, id := range order {
		e, _ := in.Catalog.Entry(id)
		st := in.Statuses[id]
		if !st.Offered || st.State != ownership.StateAbsent || st.Incomplete {
			continue
		}
		avail := catalog.SelectInstall(e, in.Bootstrap.Platform, implemented)
		if avail.Step == nil {
			continue
		}
		dep, reason := shortfall(in, e, *avail.Step)
		if dep == "" || !requires(e, dep) || out[dep] != "" {
			continue
		}
		de, ok := in.Catalog.Entry(dep)
		if !ok {
			continue
		}
		da := catalog.SelectInstall(de, in.Bootstrap.Platform, implemented)
		if da.Step != nil && KegMissing(in.Statuses[dep], *da.Step) {
			out[dep] = fmt.Sprintf("%s cannot use what is installed: %s", e.ID, reason)
		}
	}
	return out
}

// KegMissing reports whether step is a keg-only formula that no detector
// found, for a package that facman has no record of and could fully check.
// Only then may it go next to another copy of the package.
func KegMissing(st ownership.PackageStatus, step catalog.InstallStep) bool {
	if !step.KegOnly || st.Incomplete || st.Record != nil {
		return false
	}
	for _, d := range st.Detections {
		if d.Found && d.BackendRef == string(step.Backend)+":"+step.ID {
			return false
		}
	}
	return true
}

// sideBySideWarnings returns one warning per planned package that is
// already present in another copy.
func sideBySideWarnings(in Input, p plan.Plan, reasons map[string]string) []platform.Finding {
	var out []platform.Finding
	for _, a := range p.Actions {
		reason, ok := reasons[a.PackageID]
		if !ok || a.Kind != plan.ActionInstall {
			continue
		}
		name := a.PackageID
		if e, ok := in.Catalog.Entry(name); ok && e.Display != "" {
			name = e.Display
		}
		out = append(out, platform.Finding{Code: platform.CodeSideBySide, Severity: platform.SeverityWarning,
			Message: fmt.Sprintf("%s is installed next to the copy you already have, which is left as it is; %s", name, reason)})
	}
	return out
}

// shortfallFix is the manual fix for a shortfall facman cannot fix itself.
func shortfallFix(in Input, dep string) string {
	if h := in.Statuses[dep].Hint; h != "" {
		return h
	}
	return "make sure a current " + dep + " that you can install into is first on PATH, then run facman again"
}
