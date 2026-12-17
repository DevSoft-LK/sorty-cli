package parser_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/parser"
)

func TestParseInput(t *testing.T) {
	for _, tc := range []struct {
		input, name string
		args        []string
	}{
		{"  HeLP\t", "help", nil}, {"? echo", "?", []string{"echo"}},
		{"Scan-2  A\tB\u2003C", "scan-2", []string{"A", "B", "C"}},
		{"mkdir \"University Documents\"", "mkdir", []string{"University Documents"}},
		{"touch 'Assignment 01.pdf' 'ගොනුව.txt'", "touch", []string{"Assignment 01.pdf", "ගොනුව.txt"}},
		{"echo '' \"\" x", "echo", []string{"", "", "x"}},
		{"echo 'a  b'c \"it's OK\"", "echo", []string{"a  bc", "it's OK"}},
		{"cd \"E:\\My Files\\Sorty\"", "cd", []string{"E:\\My Files\\Sorty"}},
		{"echo | > $HOME *.txt", "echo", []string{"|", ">", "$HOME", "*.txt"}},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := parser.Parse(tc.input)
			if err != nil || got.Raw != tc.input || got.Name != tc.name || !slices.Equal(got.Args, tc.args) {
				t.Fatalf("got %#v, error %v", got, err)
			}
		})
	}
}
func TestParseRejectsMalformedInput(t *testing.T) {
	for code, inputs := range map[command.ErrorCode][]string{
		command.ErrEmptyCommand:   {"", " \t\n\u2003"},
		command.ErrInvalidCommand: {"''", "2echo", "-x", "bad_name", "a?", "'two words'", "écho"},
		command.ErrUnclosedQuote:  {"echo 'open", "echo \"open", "'"},
	} {
		for _, input := range inputs {
			inv, err := parser.Parse(input)
			var e *command.CommandError
			if !errors.As(err, &e) || e.Code != code || inv.Name != "" || len(inv.Args) != 0 {
				t.Errorf("%q: invocation %#v, error %#v", input, inv, err)
			}
		}
	}
}
