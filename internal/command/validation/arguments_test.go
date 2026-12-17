package validation_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/validation"
)

func TestArgumentBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name        string
		min, max, n int
		failure     string
	}{
		{"none", 0, 0, 0, ""}, {"unexpected", 0, 0, 1, "at most 0"}, {"below", 2, 3, 1, "at least 2"}, {"minimum", 2, 3, 2, ""}, {"maximum", 2, 3, 3, ""}, {"above", 2, 3, 4, "at most 3"}, {"unbounded", 1, command.UnlimitedArguments, 512, ""}, {"required", 1, command.UnlimitedArguments, 0, "at least 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := command.Definition{Name: "copy", Usage: "copy PATH", MinArgs: tc.min, MaxArgs: tc.max}
			err := validation.ValidateArguments(d, make([]string, tc.n))
			if tc.failure == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			var e *command.CommandError
			if !errors.As(err, &e) || e.Code != command.ErrInvalidArguments || e.Command != d.Name || !strings.Contains(e.Message, tc.failure) || !strings.Contains(e.Message, d.Usage) {
				t.Fatalf("unexpected error %#v", err)
			}
		})
	}
}
