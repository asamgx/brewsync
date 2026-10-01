package brewfile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParser_ParseString_Taps(t *testing.T) {
	content := `
tap "homebrew/bundle"
tap "charmbracelet/tap"
tap "homebrew/cask-fonts"
`
	parser := NewParser()
	packages, err := parser.ParseString(content)
	require.NoError(t, err)
	assert.Len(t, packages, 3)

	for _, pkg := range packages {
		assert.Equal(t, TypeTap, pkg.Type)
	}
	assert.Equal(t, "homebrew/bundle", packages[0].Name)
	assert.Equal(t, "charmbracelet/tap", packages[1].Name)
}

func TestParser_ParseString_Brews(t *testing.T) {
	content := `
brew "git"
brew "fzf"
brew "bat"
brew "libpq", link: true
brew "python@3.11"
`
	parser := NewParser()
	packages, err := parser.ParseString(content)
	require.NoError(t, err)
	assert.Len(t, packages, 5)

	for _, pkg := range packages {
		assert.Equal(t, TypeBrew, pkg.Type)
	}
	assert.Equal(t, "git", packages[0].Name)
	assert.Equal(t, "libpq", packages[3].Name)
	assert.Equal(t, "true", packages[3].Options["link"])
}

func TestParser_ParseString_Casks(t *testing.T) {
	content := `
cask "raycast"
cask "slack"
cask "visual-studio-code"
`
	parser := NewParser()
	packages, err := parser.ParseString(content)
	require.NoError(t, err)
	assert.Len(t, packages, 3)

	for _, pkg := range packages {
		assert.Equal(t, TypeCask, pkg.Type)
	}
	assert.Equal(t, "raycast", packages[0].Name)
}

func TestParser_ParseString_MAS(t *testing.T) {
	content := `
mas "Xcode", id: 497799835
mas "TestFlight", id: 899247664
`
	parser := NewParser()
	packages, err := parser.ParseString(content)
	require.NoError(t, err)
	assert.Len(t, packages, 2)

	for _, pkg := range packages {
		assert.Equal(t, TypeMas, pkg.Type)
	}
	assert.Equal(t, "Xcode", packages[0].Name)
	assert.Equal(t, "497799835", packages[0].Options["id"])
}

func TestParser_ParseString_VSCode(t *testing.T) {
	content := `
vscode "golang.go"
vscode "ms-python.python"
vscode "vscodevim.vim"
`
	parser := NewParser()
	packages, err := parser.ParseString(content)
	require.NoError(t, err)
	assert.Len(t, packages, 3)

	for _, pkg := range packages {
		assert.Equal(t, TypeVSCode, pkg.Type)
	}
	assert.Equal(t, "golang.go", packages[0].Name)
}

func TestParser_ParseString_Cursor(t *testing.T) {
	content := `
# BrewSync extension: Cursor extensions
cursor "golang.go"
cursor "ms-python.python"
`
	parser := NewParser()
	packages, err := parser.ParseString(content)
	require.NoError(t, err)
	assert.Len(t, packages, 2)

	for _, pkg := range packages {
		assert.Equal(t, TypeCursor, pkg.Type)
	}
}

func TestParser_ParseString_Go(t *testing.T) {
	content := `
# BrewSync extension: Go tools
go "golang.org/x/tools/gopls"
go "github.com/go-delve/delve/cmd/dlv"
`
	parser := NewParser()
	packages, err := parser.ParseString(content)
	require.NoError(t, err)
	assert.Len(t, packages, 2)

	for _, pkg := range packages {
		assert.Equal(t, TypeGo, pkg.Type)
	}
	assert.Equal(t, "golang.org/x/tools/gopls", packages[0].Name)
}

func TestParser_ParseString_Comments(t *testing.T) {
	content := `
# This is a comment
tap "homebrew/bundle"
# Another comment
brew "git"
`
	parser := NewParser()
	packages, err := parser.ParseString(content)
	require.NoError(t, err)
	assert.Len(t, packages, 2)
}

func TestParser_ParseString_EmptyLines(t *testing.T) {
	content := `

tap "homebrew/bundle"

brew "git"

`
	parser := NewParser()
	packages, err := parser.ParseString(content)
	require.NoError(t, err)
	assert.Len(t, packages, 2)
}

func TestParser_ParseString_MixedContent(t *testing.T) {
	content := `
# Taps
tap "homebrew/bundle"

# Formulae
brew "git"
brew "fzf"

# Casks
cask "raycast"

# VSCode
vscode "golang.go"

# Cursor (BrewSync extension)
cursor "ms-python.python"

# Go tools (BrewSync extension)
go "golang.org/x/tools/gopls"

# Mac App Store
mas "Xcode", id: 497799835
`
	parser := NewParser()
	packages, err := parser.ParseString(content)
	require.NoError(t, err)

	byType := packages.ByType()
	assert.Len(t, byType[TypeTap], 1)
	assert.Len(t, byType[TypeBrew], 2)
	assert.Len(t, byType[TypeCask], 1)
	assert.Len(t, byType[TypeVSCode], 1)
	assert.Len(t, byType[TypeCursor], 1)
	assert.Len(t, byType[TypeGo], 1)
	assert.Len(t, byType[TypeMas], 1)
}

func TestParser_ParseFile(t *testing.T) {
	// Create a temp file
	tmpDir := t.TempDir()
	brewfilePath := filepath.Join(tmpDir, "Brewfile")

	content := `tap "homebrew/bundle"
brew "git"
cask "raycast"
`
	err := os.WriteFile(brewfilePath, []byte(content), 0644)
	require.NoError(t, err)

	parser := NewParser()
	packages, err := parser.ParseFile(brewfilePath)
	require.NoError(t, err)
	assert.Len(t, packages, 3)
}

func TestParser_ParseFile_NotFound(t *testing.T) {
	parser := NewParser()
	_, err := parser.ParseFile("/nonexistent/Brewfile")
	assert.Error(t, err)
}

func TestParse_Convenience(t *testing.T) {
	tmpDir := t.TempDir()
	brewfilePath := filepath.Join(tmpDir, "Brewfile")

	content := `brew "git"`
	err := os.WriteFile(brewfilePath, []byte(content), 0644)
	require.NoError(t, err)

	packages, err := Parse(brewfilePath)
	require.NoError(t, err)
	assert.Len(t, packages, 1)
}

func TestParseContent_Convenience(t *testing.T) {
	content := `brew "git"`
	packages, err := ParseContent(content)
	require.NoError(t, err)
	assert.Len(t, packages, 1)
}

func TestParser_ParseOptions_Link(t *testing.T) {
	content := `brew "libpq", link: true`
	packages, err := ParseContent(content)
	require.NoError(t, err)
	assert.Len(t, packages, 1)
	assert.Equal(t, "true", packages[0].Options["link"])
}

func TestParser_ParseOptions_Args(t *testing.T) {
	content := `brew "neovim", args: ["HEAD"]`
	packages, err := ParseContent(content)
	require.NoError(t, err)
	assert.Len(t, packages, 1)
	assert.Contains(t, packages[0].Options["args"], "HEAD")
}

func TestParser_UnrecognizedLines(t *testing.T) {
	content := `
brew "git"
some random text
cask "raycast"
`
	packages, err := ParseContent(content)
	require.NoError(t, err)
	assert.Len(t, packages, 2) // Only valid lines
}

func TestParser_ParseString_WithDescriptions(t *testing.T) {
	content := `# Clone of cat(1) with syntax highlighting and Git integration
brew "bat"
# Lightweight and flexible command-line JSON processor
brew "jq"

# GPU-accelerated terminal emulator
cask "alacritty"

# No description here
tap "homebrew/bundle"`

	parser := NewParser()
	packages, err := parser.ParseString(content)
	require.NoError(t, err)
	assert.Len(t, packages, 4)

	// bat should have description
	assert.Equal(t, TypeBrew, packages[0].Type)
	assert.Equal(t, "bat", packages[0].Name)
	assert.Equal(t, "Clone of cat(1) with syntax highlighting and Git integration", packages[0].Description)

	// jq should have description
	assert.Equal(t, TypeBrew, packages[1].Type)
	assert.Equal(t, "jq", packages[1].Name)
	assert.Equal(t, "Lightweight and flexible command-line JSON processor", packages[1].Description)

	// alacritty should have description
	assert.Equal(t, TypeCask, packages[2].Type)
	assert.Equal(t, "alacritty", packages[2].Name)
	assert.Equal(t, "GPU-accelerated terminal emulator", packages[2].Description)

	// tap should have description
	assert.Equal(t, TypeTap, packages[3].Type)
	assert.Equal(t, "homebrew/bundle", packages[3].Name)
	assert.Equal(t, "No description here", packages[3].Description)
}

func TestParser_ParseString_NoDescription(t *testing.T) {
	content := `brew "git"
brew "fzf"
cask "raycast"`

	parser := NewParser()
	packages, err := parser.ParseString(content)
	require.NoError(t, err)
	assert.Len(t, packages, 3)

	// Packages without preceding comments should have empty descriptions
	for _, pkg := range packages {
		assert.Empty(t, pkg.Description)
	}
}

func TestParser_ParseOptions_Complex(t *testing.T) {
	t.Run("array with commas", func(t *testing.T) {
		packages, err := ParseContent(`brew "neovim", args: ["HEAD", "with-foo"], link: true`)
		require.NoError(t, err)
		require.Len(t, packages, 1)
		assert.Equal(t, `["HEAD", "with-foo"]`, packages[0].Options["args"])
		assert.Equal(t, "true", packages[0].Options["link"])
	})

	t.Run("trusted tap", func(t *testing.T) {
		packages, err := ParseContent(`tap "nikitabobko/tap", trusted: true`)
		require.NoError(t, err)
		require.Len(t, packages, 1)
		assert.Equal(t, "true", packages[0].Options["trusted"])
	})

	t.Run("trusted hash", func(t *testing.T) {
		packages, err := ParseContent(`tap "user/repo", trusted: { casks: ["a", "b"], formulae: ["c"] }`)
		require.NoError(t, err)
		require.Len(t, packages, 1)
		assert.Equal(t, `{ casks: ["a", "b"], formulae: ["c"] }`, packages[0].Options["trusted"])
	})

	t.Run("tap with custom remote", func(t *testing.T) {
		packages, err := ParseContent(`tap "user/repo", "https://example.com/repo.git", trusted: true`)
		require.NoError(t, err)
		require.Len(t, packages, 1)
		assert.Equal(t, "https://example.com/repo.git", packages[0].Options[OptionCloneTarget])
		assert.Equal(t, "true", packages[0].Options["trusted"])
	})
}

func TestParser_OptionsRoundTrip(t *testing.T) {
	lines := []string{
		`tap "nikitabobko/tap", trusted: true`,
		`tap "user/repo", "https://example.com/repo.git", trusted: true`,
		`tap "user/other", trusted: { casks: ["a", "b"] }`,
		`brew "neovim", args: ["HEAD", "with-foo"], link: true`,
		`brew "postgresql@17", link: true`,
		`cask "nikitabobko/tap/aerospace", trusted: true`,
		`mas "Xcode", id: 497799835`,
	}
	for _, line := range lines {
		t.Run(line, func(t *testing.T) {
			packages, err := ParseContent(line)
			require.NoError(t, err)
			require.Len(t, packages, 1)
			assert.Equal(t, line, formatPackage(packages[0]))
		})
	}
}

func TestParser_ParseOptions_EdgeCases(t *testing.T) {
	t.Run("trailing comment is ignored", func(t *testing.T) {
		packages, err := ParseContent(`brew "x", link: true # pinned`)
		require.NoError(t, err)
		require.Len(t, packages, 1)
		assert.Equal(t, "true", packages[0].Options["link"])
	})

	t.Run("hash in quoted remote is kept", func(t *testing.T) {
		packages, err := ParseContent(`tap "u/r", "https://example.com/r.git#main"`)
		require.NoError(t, err)
		require.Len(t, packages, 1)
		assert.Equal(t, "https://example.com/r.git#main", packages[0].Options[OptionCloneTarget])
	})

	t.Run("hash-rocket options are not treated as a remote", func(t *testing.T) {
		packages, err := ParseContent(`tap "u/r", :trusted => true`)
		require.NoError(t, err)
		require.Len(t, packages, 1)
		assert.NotContains(t, packages[0].Options, OptionCloneTarget)
		assert.Equal(t, `tap "u/r"`, formatPackage(packages[0]))
	})
}
