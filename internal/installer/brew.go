package installer

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/asamgx/brewsync/internal/brewfile"
	"github.com/asamgx/brewsync/internal/exec"
)

// BrewInstaller handles Homebrew formulae and casks
type BrewInstaller struct {
	runner *exec.Runner
}

// NewBrewInstaller creates a new Homebrew installer
func NewBrewInstaller() *BrewInstaller {
	return &BrewInstaller{
		runner: exec.Default,
	}
}

// ListTaps returns all installed taps
func (b *BrewInstaller) ListTaps() (brewfile.Packages, error) {
	lines, err := b.runner.RunLines("brew", "tap")
	if err != nil {
		return nil, err
	}

	var packages brewfile.Packages
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			packages = append(packages, brewfile.NewPackage(brewfile.TypeTap, line))
		}
	}
	return packages, nil
}

// formulaInfo is the subset of 'brew info --json=v2 --installed --formula' used by ListFormulae
type formulaInfo struct {
	Formulae []struct {
		Name      string  `json:"name"`
		FullName  string  `json:"full_name"`
		Desc      string  `json:"desc"`
		KegOnly   bool    `json:"keg_only"`
		LinkedKeg *string `json:"linked_keg"`
		Installed []struct {
			InstalledOnRequest bool `json:"installed_on_request"`
		} `json:"installed"`
	} `json:"formulae"`
}

// parseFormulaInfo converts 'brew info --json=v2' output into formula packages.
// Like 'brew bundle dump', it keeps only formulae installed on request (not
// dependencies), uses tap-qualified names (e.g. oven-sh/bun/bun), and records
// link: true for linked keg-only formulae and link: false for unlinked ones.
func parseFormulaInfo(output string) (brewfile.Packages, error) {
	var info formulaInfo
	if err := json.Unmarshal([]byte(output), &info); err != nil {
		return nil, err
	}

	var packages brewfile.Packages
	for _, f := range info.Formulae {
		onRequest := false
		for _, inst := range f.Installed {
			if inst.InstalledOnRequest {
				onRequest = true
				break
			}
		}
		if !onRequest {
			continue
		}

		name := f.FullName
		if name == "" {
			name = f.Name
		}
		if name == "" {
			continue
		}

		pkg := brewfile.NewPackage(brewfile.TypeBrew, name)
		pkg.Description = f.Desc
		linked := f.LinkedKeg != nil
		if f.KegOnly && linked {
			pkg = pkg.WithOption("link", "true")
		} else if !f.KegOnly && !linked {
			pkg = pkg.WithOption("link", "false")
		}
		packages = append(packages, pkg)
	}
	return packages, nil
}

// ListFormulae returns formulae installed on request, with tap-qualified names
// and descriptions. Falls back to 'brew list --installed-on-request' (short
// names, no descriptions) if brew info fails.
func (b *BrewInstaller) ListFormulae() (brewfile.Packages, error) {
	if output, err := b.runner.Run("brew", "info", "--json=v2", "--installed", "--formula"); err == nil {
		if packages, err := parseFormulaInfo(output); err == nil {
			return packages, nil
		}
	}

	lines, err := b.runner.RunLines("brew", "list", "--formula", "--installed-on-request", "-1")
	if err != nil {
		return nil, err
	}

	var packages brewfile.Packages
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			packages = append(packages, brewfile.NewPackage(brewfile.TypeBrew, line))
		}
	}
	return packages, nil
}

// caskInfo is the subset of 'brew info --json=v2 --installed --cask' used by ListCasks
type caskInfo struct {
	Casks []struct {
		Token     string `json:"token"`
		FullToken string `json:"full_token"`
		Desc      string `json:"desc"`
	} `json:"casks"`
}

// parseCaskInfo converts 'brew info --json=v2' output into cask packages,
// keeping tap-qualified names (e.g. nikitabobko/tap/aerospace) and descriptions
// to match 'brew bundle dump' output
func parseCaskInfo(output string) (brewfile.Packages, error) {
	var info caskInfo
	if err := json.Unmarshal([]byte(output), &info); err != nil {
		return nil, err
	}

	var packages brewfile.Packages
	for _, c := range info.Casks {
		name := c.FullToken
		if name == "" {
			name = c.Token
		}
		if name == "" {
			continue
		}
		pkg := brewfile.NewPackage(brewfile.TypeCask, name)
		pkg.Description = c.Desc
		packages = append(packages, pkg)
	}
	return packages, nil
}

// ListCasks returns all installed casks with tap-qualified names and descriptions.
// Falls back to 'brew list --cask' (short names, no descriptions) if brew info fails.
func (b *BrewInstaller) ListCasks() (brewfile.Packages, error) {
	if output, err := b.runner.Run("brew", "info", "--json=v2", "--installed", "--cask"); err == nil {
		if packages, err := parseCaskInfo(output); err == nil {
			return packages, nil
		}
	}

	lines, err := b.runner.RunLines("brew", "list", "--cask", "-1")
	if err != nil {
		return nil, err
	}

	var packages brewfile.Packages
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			packages = append(packages, brewfile.NewPackage(brewfile.TypeCask, line))
		}
	}
	return packages, nil
}

// TrustedEntries is the output of 'brew trust --json=v1' (Homebrew 7+)
type TrustedEntries struct {
	Taps     []string `json:"taps"`
	Formulae []string `json:"formulae"`
	Casks    []string `json:"casks"`
	Commands []string `json:"commands"`
}

// ListTrusted returns the taps, formulae and casks trusted via 'brew trust'.
// Returns an error on Homebrew versions without tap trust.
func (b *BrewInstaller) ListTrusted() (TrustedEntries, error) {
	var trusted TrustedEntries
	output, err := b.runner.Run("brew", "trust", "--json=v1")
	if err != nil {
		return trusted, err
	}
	err = json.Unmarshal([]byte(output), &trusted)
	return trusted, err
}

// MarkTrusted sets trusted: true on taps, formulae and casks listed in trusted,
// matching what 'brew bundle dump' writes on Homebrew 7+
func MarkTrusted(pkgs brewfile.Packages, trusted TrustedEntries) brewfile.Packages {
	sets := map[brewfile.PackageType]map[string]bool{
		brewfile.TypeTap:  toLowerSet(trusted.Taps),
		brewfile.TypeBrew: toLowerSet(trusted.Formulae),
		brewfile.TypeCask: toLowerSet(trusted.Casks),
	}

	result := make(brewfile.Packages, len(pkgs))
	for i, pkg := range pkgs {
		if set, ok := sets[pkg.Type]; ok && set[strings.ToLower(pkg.Name)] {
			pkg = pkg.WithOption("trusted", "true")
		}
		result[i] = pkg
	}
	return result
}

func toLowerSet(items []string) map[string]bool {
	set := make(map[string]bool, len(items))
	for _, item := range items {
		set[strings.ToLower(item)] = true
	}
	return set
}

// CollectPackages gathers taps, formulae and casks for a Brewfile. With
// useBundle it prefers 'brew bundle dump' (descriptions, trust and link
// options included), writing to tmpFile. If that fails, or useBundle is false,
// it collects via brew info/list and adds trust from 'brew trust', so a
// Brewfile is never written without Homebrew packages. warn reports why
// brew bundle dump was skipped and may be nil.
func (b *BrewInstaller) CollectPackages(useBundle bool, tmpFile string, warn func(format string, args ...any)) (brewfile.Packages, error) {
	if warn == nil {
		warn = func(string, ...any) {}
	}

	if useBundle {
		defer os.Remove(tmpFile)
		if err := b.DumpToFile(tmpFile); err != nil {
			warn("brew bundle dump failed (%v), collecting via brew list instead", err)
		} else if pkgs, err := brewfile.Parse(tmpFile); err != nil {
			warn("failed to parse brew bundle output (%v), collecting via brew list instead", err)
		} else {
			return pkgs, nil
		}
	}

	pkgs, err := b.ListAll()
	if err != nil {
		return nil, err
	}
	// Older Homebrew has no 'brew trust'; nothing to mark then
	if trusted, err := b.ListTrusted(); err == nil {
		pkgs = MarkTrusted(pkgs, trusted)
	}
	return pkgs, nil
}

// ListAll returns all taps, formulae, and casks
func (b *BrewInstaller) ListAll() (brewfile.Packages, error) {
	var all brewfile.Packages

	taps, err := b.ListTaps()
	if err != nil {
		return nil, fmt.Errorf("failed to list taps: %w", err)
	}
	all = append(all, taps...)

	formulae, err := b.ListFormulae()
	if err != nil {
		return nil, fmt.Errorf("failed to list formulae: %w", err)
	}
	all = append(all, formulae...)

	casks, err := b.ListCasks()
	if err != nil {
		return nil, fmt.Errorf("failed to list casks: %w", err)
	}
	all = append(all, casks...)

	return all, nil
}

// List returns all installed packages (alias for ListAll)
func (b *BrewInstaller) List() (brewfile.Packages, error) {
	return b.ListAll()
}

// Install installs a package
func (b *BrewInstaller) Install(pkg brewfile.Package) error {
	return b.InstallWithProgress(pkg, nil)
}

// InstallWithProgress installs a package and streams output to a callback
func (b *BrewInstaller) InstallWithProgress(pkg brewfile.Package, onOutput func(line string)) error {
	var args []string

	switch pkg.Type {
	case brewfile.TypeTap:
		args = []string{"tap", pkg.Name}
	case brewfile.TypeBrew:
		args = []string{"install", pkg.Name}
	case brewfile.TypeCask:
		args = []string{"install", "--cask", pkg.Name}
	default:
		return nil
	}

	// If no callback provided, use the regular Run method
	if onOutput == nil {
		_, err := b.runner.Run("brew", args...)
		return err
	}

	// Use streaming method with callback
	return b.runner.RunWithOutput("brew", args, onOutput)
}

// Uninstall removes a package
func (b *BrewInstaller) Uninstall(pkg brewfile.Package) error {
	switch pkg.Type {
	case brewfile.TypeTap:
		_, err := b.runner.Run("brew", "untap", pkg.Name)
		return err
	case brewfile.TypeBrew:
		_, err := b.runner.Run("brew", "uninstall", pkg.Name)
		return err
	case brewfile.TypeCask:
		_, err := b.runner.Run("brew", "uninstall", "--cask", pkg.Name)
		return err
	default:
		return nil
	}
}

// IsAvailable checks if brew is available
func (b *BrewInstaller) IsAvailable() bool {
	return b.runner.Exists("brew")
}

// DumpToFile runs brew bundle dump to a file with descriptions.
// Older Homebrew needs the --describe flag for descriptions; Homebrew 7+
// includes them by default and rejects the flag, so fall back to a plain
// dump when --describe fails.
func (b *BrewInstaller) DumpToFile(path string) error {
	if _, err := b.runner.Run("brew", "bundle", "dump", "--force", "--describe", "--file="+path); err == nil {
		return nil
	}
	_, err := b.runner.Run("brew", "bundle", "dump", "--force", "--file="+path)
	return err
}
