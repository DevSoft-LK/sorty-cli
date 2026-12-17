package handlers_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/handlers"
)

func TestHelpListsRegisteredCommands(t *testing.T) {
	r := builtinRegistry(t)
	got, err := handlers.Help(r)(context.Background(), nil)
	if err != nil || got.Status != command.StatusInfo || got.Message != "Available commands" || len(got.Lines) < r.Count() {
		t.Fatalf("%+v %v", got, err)
	}
	for i, d := range r.List() {
		if strings.Join(strings.Fields(got.Lines[i]), " ") != d.Name+" "+d.Description {
			t.Errorf("unexpected help row %q", got.Lines[i])
		}
	}
}
func TestDetailedHelp(t *testing.T) {
	help := handlers.Help(builtinRegistry(t))
	for _, tc := range []struct{ name, title, usage, alias string }{
		{"cls", "clear", "clear", "cls"}, {"?", "help", "help [command]", "?"}, {"about", "about", "about", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := help(context.Background(), []string{tc.name})
			if err != nil || got.Message != tc.title || got.Status != command.StatusInfo || !slices.Contains(got.Lines, "Usage: "+tc.usage) || !slices.Contains(got.Lines, "Category: utility") {
				t.Fatalf("%+v %v", got, err)
			}
			if tc.alias == "" {
				if strings.Contains(strings.Join(got.Lines, " "), "Aliases:") {
					t.Error("spurious alias line")
				}
			} else if !slices.Contains(got.Lines, "Aliases: "+tc.alias) {
				t.Error("missing alias")
			}
		})
	}
}
func TestHelpUnknownTopic(t *testing.T) {
	_, err := handlers.Help(builtinRegistry(t))(context.Background(), []string{"missing"})
	var e *command.CommandError
	if !errors.As(err, &e) || e.Code != command.ErrUnknownCommand || e.Command != "missing" {
		t.Fatalf("%#v", err)
	}
}
