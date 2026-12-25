package brewfile

import (
	"fmt"
	"strings"
)

// PackageType represents the type of package
type PackageType string

const (
	TypeTap         PackageType = "tap"
	TypeBrew        PackageType = "brew"
	TypeCask        PackageType = "cask"
	TypeVSCode      PackageType = "vscode"
	TypeCursor      PackageType = "cursor"
	TypeAntigravity PackageType = "antigravity"
	TypeGo          PackageType = "go"
	TypeCargo       PackageType = "cargo"
	TypeMas         PackageType = "mas"
)

// AllTypes returns all package types
func AllTypes() []PackageType {
	return []PackageType{
		TypeTap,
		TypeBrew,
		TypeCask,
		TypeVSCode,
		TypeCursor,
		TypeAntigravity,
		TypeGo,
		TypeCargo,
		TypeMas,
	}
}

// ParsePackageType parses a string into a PackageType
func ParsePackageType(s string) (PackageType, error) {
	switch strings.ToLower(s) {
	case "tap":
		return TypeTap, nil
	case "brew":
		return TypeBrew, nil
	case "cask":
		return TypeCask, nil
	case "vscode":
		return TypeVSCode, nil
	case "cursor":
		return TypeCursor, nil
	case "antigravity", "agy":
		return TypeAntigravity, nil
	case "go":
		return TypeGo, nil
	case "cargo":
		return TypeCargo, nil
	case "mas":
		return TypeMas, nil
	default:
		return "", fmt.Errorf("unknown package type: %s", s)
	}
}

// OptionCloneTarget stores a tap's positional custom remote URL
// (tap "user/repo", "https://..."), which is written back positionally.
const OptionCloneTarget = "clone_target"

// OptionSource is the git URL of a cargo crate that isn't on crates.io
// (cargo "tool", source: "https://..."), in the format brew bundle uses.
const OptionSource = "source"

// Package represents a single package entry
type Package struct {
	Type        PackageType       `json:"type" yaml:"type"`
	Name        string            `json:"name" yaml:"name"`
	FullName    string            `json:"full_name,omitempty" yaml:"full_name,omitempty"` // For mas: app name
	Options     map[string]string `json:"options,omitempty" yaml:"options,omitempty"`     // link: true, id: 123, etc.
	Description string            `json:"description,omitempty" yaml:"description,omitempty"`
}

// NewPackage creates a new package
func NewPackage(t PackageType, name string) Package {
	return Package{
		Type: t,
		Name: name,
	}
}

// WithOption adds an option to the package
func (p Package) WithOption(key, value string) Package {
	if p.Options == nil {
		p.Options = make(map[string]string)
	}
	p.Options[key] = value
	return p
}

// ID returns a unique identifier for the package
func (p Package) ID() string {
	return fmt.Sprintf("%s:%s", p.Type, p.Name)
}

// String returns a human-readable representation
func (p Package) String() string {
	if p.FullName != "" {
		return fmt.Sprintf("%s (%s)", p.Name, p.FullName)
	}
	return p.Name
}

// Packages is a collection of packages
type Packages []Package

// ByType groups packages by their type
func (ps Packages) ByType() map[PackageType][]Package {
	result := make(map[PackageType][]Package)
	for _, p := range ps {
		result[p.Type] = append(result[p.Type], p)
	}
	return result
}

// Filter returns packages matching the given types
func (ps Packages) Filter(types ...PackageType) Packages {
	if len(types) == 0 {
		return ps
	}

	typeSet := make(map[PackageType]bool)
	for _, t := range types {
		typeSet[t] = true
	}

	var result Packages
	for _, p := range ps {
		if typeSet[p.Type] {
			result = append(result, p)
		}
	}
	return result
}

// Names returns just the names of packages
func (ps Packages) Names() []string {
	names := make([]string, len(ps))
	for i, p := range ps {
		names[i] = p.Name
	}
	return names
}

// Contains checks if a package with the given ID exists
func (ps Packages) Contains(id string) bool {
	for _, p := range ps {
		if p.ID() == id {
			return true
		}
	}
	return false
}

// AddUnique appends packages that don't already exist in the collection
// Returns the updated Packages with only unique packages added
func (ps Packages) AddUnique(packages ...Package) Packages {
	result := ps
	for _, pkg := range packages {
		if !ps.Contains(pkg.ID()) {
			result = append(result, pkg)
		}
	}
	return result
}

// MergeUnique combines two package lists, removing duplicates
// If a package exists in both, the one from 'other' is used (preserving descriptions)
func (ps Packages) MergeUnique(other Packages) Packages {
	// Create a map for quick lookup
	seen := make(map[string]Package)

	// Add packages from current list
	for _, p := range ps {
		seen[p.ID()] = p
	}

	// Add or update with packages from other list
	for _, p := range other {
		seen[p.ID()] = p
	}

	// Convert back to slice
	result := make(Packages, 0, len(seen))
	for _, p := range seen {
		result = append(result, p)
	}

	return result
}
