package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/asamgx/brewsync/internal/brewfile"
	"github.com/asamgx/brewsync/internal/config"
)

func TestFilterSyncChanges(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".config", "brewsync")
	require.NoError(t, os.MkdirAll(dir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(`
machines:
  mini: {hostname: mini, brewfile: /tmp/mini}
current_machine: mini
machine_specific:
  mini: {brew: [redis]}
`), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "ignore.yaml"), []byte(`
global:
  categories: [mas]
  packages: {cask: [vpn]}
machines:
  mini: {categories: [cargo]}
`), 0644))
	require.NoError(t, config.Init())
	cfg, err := config.Load()
	require.NoError(t, err)

	git := brewfile.NewPackage(brewfile.TypeBrew, "git")
	redis := brewfile.NewPackage(brewfile.TypeBrew, "redis")
	vpn := brewfile.NewPackage(brewfile.TypeCask, "vpn")
	imovie := brewfile.NewPackage(brewfile.TypeMas, "iMovie")
	crate := brewfile.NewPackage(brewfile.TypeCargo, "snitchy")

	toInstall, toRemove, protected := filterSyncChanges(cfg, "mini",
		brewfile.Packages{git, vpn, imovie, crate},
		brewfile.Packages{git, redis, vpn, imovie, crate})

	assert.Equal(t, brewfile.Packages{git}, toInstall)
	assert.Equal(t, brewfile.Packages{git}, toRemove)
	assert.Equal(t, brewfile.Packages{redis, vpn, imovie, crate}, protected)
}
