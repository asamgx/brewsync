package installer

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/asamgx/brewsync/internal/brewfile"
	"github.com/asamgx/brewsync/internal/exec"
)

// cargoTimeout is longer than the default because cargo compiles from source
const cargoTimeout = 30 * time.Minute

// Matches a crate line of 'cargo install --list', e.g.
//
//	ripgrep v14.1.0:
//	tool v0.1.0 (https://github.com/user/tool?tag=v0.1.0#4256b411):
//	tool v0.1.0 (/Users/me/code/tool):
var cargoListPattern = regexp.MustCompile(`^([^\s:]+)\s+v[0-9A-Za-z.+-]+(?:\s+\((.+)\))?:?$`)

// Matches git URLs that other machines can install from
var cargoGitPattern = regexp.MustCompile(`^(?:ssh|git|https?)://`)

// CargoInstaller handles Rust crates installed with cargo
type CargoInstaller struct {
	runner *exec.Runner
}

// NewCargoInstaller creates a new cargo installer
func NewCargoInstaller() *CargoInstaller {
	return &CargoInstaller{
		runner: &exec.Runner{Timeout: cargoTimeout},
	}
}

// List returns the installed crates that other machines can install
func (c *CargoInstaller) List() (brewfile.Packages, error) {
	packages, _, err := c.listCrates()
	return packages, err
}

func (c *CargoInstaller) listCrates() (packages brewfile.Packages, local []string, err error) {
	output, err := c.runner.Run("cargo", "install", "--list")
	if err != nil {
		return nil, nil, err
	}
	packages, local = parseCargoList(output)
	return packages, local, nil
}

// parseCargoList parses 'cargo install --list'. Crates built from a local
// folder are returned separately, as other machines can't install them.
func parseCargoList(output string) (packages brewfile.Packages, local []string) {
	for _, line := range strings.Split(output, "\n") {
		// Indented lines are the crate's binaries and don't match
		match := cargoListPattern.FindStringSubmatch(strings.TrimRight(line, "\r "))
		if match == nil {
			continue
		}

		name, origin := match[1], match[2]
		pkg := brewfile.NewPackage(brewfile.TypeCargo, name)
		if origin != "" {
			if !cargoGitPattern.MatchString(origin) {
				local = append(local, name)
				continue
			}
			// Drop the resolved commit so upgrades don't change the entry
			source, _, _ := strings.Cut(origin, "#")
			pkg = pkg.WithOption(brewfile.OptionSource, source)
		}
		packages = append(packages, pkg)
	}
	return packages, local
}

// MergeInto replaces the cargo entries in all with the crates cargo reports.
// 'brew bundle dump' lists crates built from a local folder as if they came
// from crates.io, so its cargo entries can't be kept as they are. On error,
// all is returned unchanged.
func (c *CargoInstaller) MergeInto(all brewfile.Packages) (merged brewfile.Packages, found int, local []string, err error) {
	crates, local, err := c.listCrates()
	if err != nil {
		return all, 0, nil, err
	}
	return replaceCargo(all, crates), len(crates), local, nil
}

func replaceCargo(all, crates brewfile.Packages) brewfile.Packages {
	merged := make(brewfile.Packages, 0, len(all)+len(crates))
	for _, pkg := range all {
		if pkg.Type != brewfile.TypeCargo {
			merged = append(merged, pkg)
		}
	}
	return append(merged, crates...)
}

// Install installs a crate
func (c *CargoInstaller) Install(pkg brewfile.Package) error {
	return c.InstallWithProgress(pkg, nil)
}

// InstallWithProgress installs a crate and streams output to a callback
func (c *CargoInstaller) InstallWithProgress(pkg brewfile.Package, onOutput func(line string)) error {
	args, err := cargoInstallArgs(pkg)
	if err != nil {
		return err
	}

	// Keep cargo's own error, which streaming would otherwise reduce to an
	// exit status. stdout and stderr are streamed concurrently.
	var mu sync.Mutex
	var reason string
	err = c.runner.RunWithOutput("cargo", args, func(line string) {
		mu.Lock()
		defer mu.Unlock()
		if reason == "" && strings.HasPrefix(line, "error") {
			reason = line
		}
		if onOutput != nil {
			onOutput(line)
		}
	})
	if err != nil && reason != "" {
		return fmt.Errorf("%w: %s", err, reason)
	}
	return err
}

// cargoInstallArgs builds the 'cargo install' arguments. cargo reports a
// chosen branch, tag or rev as a URL query, but --git only takes it as a flag.
func cargoInstallArgs(pkg brewfile.Package) ([]string, error) {
	args := []string{"install", "--locked"}

	if source := pkg.Options[brewfile.OptionSource]; source != "" {
		if !cargoGitPattern.MatchString(source) {
			return nil, fmt.Errorf("unsupported cargo source %q: expected a git URL", source)
		}
		url, query, hasQuery := strings.Cut(source, "?")
		args = append(args, "--git", url)
		if hasQuery {
			key, value, _ := strings.Cut(query, "=")
			switch key {
			case "branch", "tag", "rev":
				args = append(args, "--"+key, value)
			default:
				return nil, fmt.Errorf("unsupported cargo source %q: expected a branch, tag or rev", source)
			}
		}
	}

	return append(args, pkg.Name), nil
}

// Uninstall removes a crate
func (c *CargoInstaller) Uninstall(pkg brewfile.Package) error {
	_, err := c.runner.Run("cargo", "uninstall", pkg.Name)
	return err
}

// IsAvailable checks if cargo is available
func (c *CargoInstaller) IsAvailable() bool {
	return c.runner.Exists("cargo")
}
