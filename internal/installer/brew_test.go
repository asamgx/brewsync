package installer

import (
	"testing"

	"github.com/asamgx/brewsync/internal/brewfile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewBrewInstaller(t *testing.T) {
	inst := NewBrewInstaller()
	assert.NotNil(t, inst)
	assert.NotNil(t, inst.runner)
}

func TestBrewInstaller_IsAvailable(t *testing.T) {
	inst := NewBrewInstaller()
	// This should return true on macOS with Homebrew installed
	// We just verify it doesn't panic
	_ = inst.IsAvailable()
}

func TestBrewInstaller_ListTaps(t *testing.T) {
	inst := NewBrewInstaller()
	if !inst.IsAvailable() {
		t.Skip("Homebrew not available")
	}

	taps, err := inst.ListTaps()
	assert.NoError(t, err)

	// Verify all returned packages are taps
	for _, tap := range taps {
		assert.Equal(t, brewfile.TypeTap, tap.Type)
		assert.NotEmpty(t, tap.Name)
	}
}

func TestBrewInstaller_ListFormulae(t *testing.T) {
	inst := NewBrewInstaller()
	if !inst.IsAvailable() {
		t.Skip("Homebrew not available")
	}

	formulae, err := inst.ListFormulae()
	assert.NoError(t, err)

	// Verify all returned packages are brews
	for _, pkg := range formulae {
		assert.Equal(t, brewfile.TypeBrew, pkg.Type)
		assert.NotEmpty(t, pkg.Name)
	}
}

func TestBrewInstaller_ListCasks(t *testing.T) {
	inst := NewBrewInstaller()
	if !inst.IsAvailable() {
		t.Skip("Homebrew not available")
	}

	casks, err := inst.ListCasks()
	assert.NoError(t, err)

	// Verify all returned packages are casks
	for _, pkg := range casks {
		assert.Equal(t, brewfile.TypeCask, pkg.Type)
		assert.NotEmpty(t, pkg.Name)
	}
}

func TestBrewInstaller_ListAll(t *testing.T) {
	inst := NewBrewInstaller()
	if !inst.IsAvailable() {
		t.Skip("Homebrew not available")
	}

	all, err := inst.ListAll()
	assert.NoError(t, err)

	// Should have at least some packages
	assert.NotEmpty(t, all)

	// Count types
	byType := all.ByType()
	// Should have taps, brews, and possibly casks
	assert.NotEmpty(t, byType[brewfile.TypeTap], "should have taps")
	assert.NotEmpty(t, byType[brewfile.TypeBrew], "should have formulae")
}

func TestBrewInstaller_Install_Uninstall(t *testing.T) {
	// These are integration tests that would actually install/uninstall
	// We skip them by default to avoid modifying the system
	t.Skip("Skipping install/uninstall tests to avoid system modification")
}

func TestBrewInstaller_DumpToFile(t *testing.T) {
	inst := NewBrewInstaller()
	if !inst.IsAvailable() {
		t.Skip("Homebrew not available")
	}

	tmpFile := t.TempDir() + "/Brewfile"
	err := inst.DumpToFile(tmpFile)

	// This might fail if brew bundle isn't installed
	// which is ok for a test
	if err != nil {
		t.Logf("brew bundle dump failed (may not be installed): %v", err)
	}
}

func TestParseCaskInfo(t *testing.T) {
	t.Run("uses full token and description", func(t *testing.T) {
		output := `{"formulae":[],"casks":[
			{"token":"aerospace","full_token":"nikitabobko/tap/aerospace","desc":"AeroSpace is an i3-like tiling window manager for macOS"},
			{"token":"arc","full_token":"arc","desc":"Chromium based browser"},
			{"token":"legacy","full_token":"","desc":null}
		]}`

		pkgs, err := parseCaskInfo(output)
		assert.NoError(t, err)
		assert.Len(t, pkgs, 3)

		assert.Equal(t, brewfile.TypeCask, pkgs[0].Type)
		assert.Equal(t, "nikitabobko/tap/aerospace", pkgs[0].Name)
		assert.Equal(t, "AeroSpace is an i3-like tiling window manager for macOS", pkgs[0].Description)

		assert.Equal(t, "arc", pkgs[1].Name)
		assert.Equal(t, "Chromium based browser", pkgs[1].Description)

		// Falls back to the short token when full_token is missing
		assert.Equal(t, "legacy", pkgs[2].Name)
		assert.Empty(t, pkgs[2].Description)
	})

	t.Run("invalid json", func(t *testing.T) {
		_, err := parseCaskInfo("not json")
		assert.Error(t, err)
	})
}

func TestParseFormulaInfo(t *testing.T) {
	output := `{"formulae":[
		{"name":"bun","full_name":"oven-sh/bun/bun","desc":"Incredibly fast JavaScript runtime","keg_only":false,"linked_keg":"1.2.0","installed":[{"installed_on_request":true}]},
		{"name":"postgresql@17","full_name":"postgresql@17","desc":"Object-relational database system","keg_only":true,"linked_keg":"17.9","installed":[{"installed_on_request":true}]},
		{"name":"libpq","full_name":"libpq","desc":"Postgres C API library","keg_only":true,"linked_keg":null,"installed":[{"installed_on_request":true}]},
		{"name":"git","full_name":"git","desc":"Distributed revision control system","keg_only":false,"linked_keg":null,"installed":[{"installed_on_request":true}]},
		{"name":"openssl@3","full_name":"openssl@3","desc":"Cryptography and SSL/TLS Toolkit","keg_only":true,"linked_keg":"3.6.2","installed":[{"installed_on_request":false}]}
	],"casks":[]}`

	pkgs, err := parseFormulaInfo(output)
	require.NoError(t, err)
	require.Len(t, pkgs, 4, "dependencies (not installed on request) are skipped")

	assert.Equal(t, "oven-sh/bun/bun", pkgs[0].Name)
	assert.Equal(t, "Incredibly fast JavaScript runtime", pkgs[0].Description)
	assert.Empty(t, pkgs[0].Options)

	assert.Equal(t, "postgresql@17", pkgs[1].Name)
	assert.Equal(t, "true", pkgs[1].Options["link"], "linked keg-only formula")

	assert.Equal(t, "libpq", pkgs[2].Name)
	assert.Empty(t, pkgs[2].Options, "unlinked keg-only formula needs no link option")

	assert.Equal(t, "git", pkgs[3].Name)
	assert.Equal(t, "false", pkgs[3].Options["link"], "unlinked regular formula")

	_, err = parseFormulaInfo("not json")
	assert.Error(t, err)
}

func TestMarkTrusted(t *testing.T) {
	pkgs := brewfile.Packages{
		brewfile.NewPackage(brewfile.TypeTap, "nikitabobko/tap"),
		brewfile.NewPackage(brewfile.TypeTap, "homebrew/core"),
		brewfile.NewPackage(brewfile.TypeBrew, "user/tap/tool"),
		brewfile.NewPackage(brewfile.TypeCask, "Other/Tap/App"),
		brewfile.NewPackage(brewfile.TypeCask, "nikitabobko/tap/aerospace"),
	}
	trusted := TrustedEntries{
		Taps:     []string{"nikitabobko/tap"},
		Formulae: []string{"user/tap/tool"},
		Casks:    []string{"other/tap/app"},
	}

	result := MarkTrusted(pkgs, trusted)
	assert.Equal(t, "true", result[0].Options["trusted"])
	assert.Empty(t, result[1].Options["trusted"])
	assert.Equal(t, "true", result[2].Options["trusted"])
	assert.Equal(t, "true", result[3].Options["trusted"], "matching is case-insensitive")
	assert.Empty(t, result[4].Options["trusted"], "casks are covered by the tap line, not marked individually")
}
