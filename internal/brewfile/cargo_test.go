package brewfile

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCargo_RoundTrip(t *testing.T) {
	const content = `cargo "ripgrep"
cargo "tool", source: "https://github.com/user/tool?tag=v1.0.0"
`
	pkgs, err := NewParser().ParseString(content)
	require.NoError(t, err)
	require.Len(t, pkgs, 2)
	assert.Equal(t, TypeCargo, pkgs[0].Type)
	assert.Equal(t, "https://github.com/user/tool?tag=v1.0.0", pkgs[1].Options[OptionSource])
	assert.Equal(t, content, NewWriter(pkgs).Format())
}
