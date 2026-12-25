package cli

import (
	"strings"

	"github.com/asamgx/brewsync/internal/brewfile"
	"github.com/asamgx/brewsync/internal/installer"
)

// skipUnavailable drops packages whose tool isn't installed on this machine,
// saying what was left out, so optional tools don't show up as failures.
func skipUnavailable(mgr *installer.Manager, pkgs brewfile.Packages) brewfile.Packages {
	available, unavailable := mgr.SplitAvailable(pkgs)
	byType := unavailable.ByType()
	for _, t := range brewfile.AllTypes() {
		if skipped := brewfile.Packages(byType[t]); len(skipped) > 0 {
			printInfo("Skipping %d %s package(s), %s isn't available on this machine: %s",
				len(skipped), t, t, strings.Join(skipped.Names(), ", "))
		}
	}
	return available
}
