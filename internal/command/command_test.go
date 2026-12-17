package command_test

import (
	"context"
	"slices"
	"testing"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/dispatcher"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
)

// A new command should work through the public API without a terminal.
func TestCustomCommandContract(t *testing.T) {
	r := registry.New()
	def := command.Definition{Name: "move-file2", Aliases: []string{"mv"}, Category: command.CategoryFilesystem, Description: "Move a file", Usage: "move-file2 SOURCE DEST", MinArgs: 2, MaxArgs: 2}
	var received []string
	err := r.Register(def, func(_ context.Context, args []string) (command.Result, error) {
		received = args
		return command.Success("moved"), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	inv := command.Invocation{Name: "mv", Args: []string{"File A", "Folder B"}}
	result := dispatcher.New(r).ExecuteInvocation(context.Background(), inv)
	if !slices.Equal(received, inv.Args) || result.Status != command.StatusSuccess || result.Message != "moved" {
		t.Fatalf("args %q, result %+v", received, result)
	}
}
