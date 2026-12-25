package installer

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asamgx/brewsync/internal/brewfile"
)

const cargoListOutput = `ripgrep v14.1.0:
    rg
snitchy v0.1.0 (https://github.com/asamgx/snitchy?tag=v0.1.0#4256b411):
    snitchy
localtool v0.1.0 (/Users/me/my code/localtool):
    localtool
`

func gitCrate(name, source string) brewfile.Package {
	return brewfile.NewPackage(brewfile.TypeCargo, name).WithOption(brewfile.OptionSource, source)
}

// fakeCargo puts a cargo script on PATH, as the only command available
func fakeCargo(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "cargo"), []byte("#!/bin/sh\n"+script), 0755))
	t.Setenv("PATH", dir)
}

func TestParseCargoList(t *testing.T) {
	packages, local := parseCargoList(cargoListOutput)

	assert.Equal(t, brewfile.Packages{
		brewfile.NewPackage(brewfile.TypeCargo, "ripgrep"),
		gitCrate("snitchy", "https://github.com/asamgx/snitchy?tag=v0.1.0"),
	}, packages)
	assert.Equal(t, []string{"localtool"}, local)

	packages, local = parseCargoList("")
	assert.Empty(t, packages)
	assert.Empty(t, local)
}

func TestReplaceCargo_DropsLocalCratesFromBrewBundle(t *testing.T) {
	git := brewfile.NewPackage(brewfile.TypeBrew, "git")
	ripgrep := brewfile.NewPackage(brewfile.TypeCargo, "ripgrep")
	all := brewfile.Packages{git, ripgrep, brewfile.NewPackage(brewfile.TypeCargo, "localtool")}

	assert.Equal(t, brewfile.Packages{git, ripgrep}, replaceCargo(all, brewfile.Packages{ripgrep}))
}

func TestCargoInstaller_MergeInto_KeepsPackagesOnError(t *testing.T) {
	fakeCargo(t, "exit 1\n")
	all := brewfile.Packages{brewfile.NewPackage(brewfile.TypeCargo, "ripgrep")}

	merged, _, _, err := NewCargoInstaller().MergeInto(all)
	assert.Error(t, err)
	assert.Equal(t, all, merged)
}

func TestCargoInstallArgs(t *testing.T) {
	const url = "https://github.com/user/tool"
	tests := []struct {
		name string
		pkg  brewfile.Package
		want []string
	}{
		{"registry", brewfile.NewPackage(brewfile.TypeCargo, "tool"), []string{"install", "--locked", "tool"}},
		{"git", gitCrate("tool", url), []string{"install", "--locked", "--git", url, "tool"}},
		{"git tag", gitCrate("tool", url+"?tag=v1"), []string{"install", "--locked", "--git", url, "--tag", "v1", "tool"}},
		{"git branch", gitCrate("tool", url+"?branch=dev"), []string{"install", "--locked", "--git", url, "--branch", "dev", "tool"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args, err := cargoInstallArgs(tt.pkg)
			require.NoError(t, err)
			assert.Equal(t, tt.want, args)
		})
	}

	for _, source := range []string{"/Users/me/tool", url + "?other=1"} {
		_, err := cargoInstallArgs(gitCrate("tool", source))
		assert.Error(t, err, source)
	}
}

func TestCargoInstaller_Install_ReportsCargoError(t *testing.T) {
	fakeCargo(t, "echo 'Updating crates.io index' >&2\necho 'error: requires rustc 1.100' >&2\nexit 101\n")

	err := NewCargoInstaller().Install(brewfile.NewPackage(brewfile.TypeCargo, "tool"))
	assert.ErrorContains(t, err, "requires rustc 1.100")
}

func TestManager_SplitAvailable(t *testing.T) {
	crate := brewfile.NewPackage(brewfile.TypeCargo, "ripgrep")
	tool := brewfile.NewPackage(brewfile.TypeGo, "golang.org/x/tools/gopls")

	fakeCargo(t, "")
	available, unavailable := NewManager().SplitAvailable(brewfile.Packages{crate, tool})
	assert.Equal(t, brewfile.Packages{crate}, available)
	assert.Equal(t, brewfile.Packages{tool}, unavailable)
}
