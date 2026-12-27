package shell

import (
	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/organization"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestDetailsBars(t *testing.T) {
	r := command.Result{Message: "/Downloads", Details: &organization.Details{Files: 8, Folders: 1, Bytes: 345, Groups: []organization.Group{{Name: "Images", Count: 2}, {Name: "Documents", Count: 6}}}}
	output := ansi.Strip(renderResult(r))
	require.Contains(t, output, "Files 8   Folders 1   Size 345 B")
	require.Contains(t, output, "███·········")
	require.Contains(t, output, "25.0%")
	require.Contains(t, output, "75.0%")
}
