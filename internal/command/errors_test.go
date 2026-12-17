package command_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
)

func TestCommandErrorFormatting(t *testing.T) {
	for _, tc := range []struct{ name, want string }{{"", "Missing input"}, {"echo", "echo: Missing input"}} {
		e := command.NewError(command.ErrInvalidArguments, tc.name, "Missing input")
		if e.Code != command.ErrInvalidArguments || e.Command != tc.name || e.Message != "Missing input" || e.Error() != tc.want || errors.Unwrap(e) != nil {
			t.Errorf("unexpected error %#v", e)
		}
	}
}
func TestCommandErrorChain(t *testing.T) {
	cause := errors.New("internal detail")
	e := command.WrapError(command.ErrExecutionFailed, "scan", "Failed", cause)
	outer := fmt.Errorf("dispatch: %w", e)
	var got *command.CommandError
	if !errors.Is(outer, cause) || !errors.As(outer, &got) || got != e || got.Code != command.ErrExecutionFailed || e.Error() != "scan: Failed" {
		t.Fatalf("bad chain %v", outer)
	}
}
