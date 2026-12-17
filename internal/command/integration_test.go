package command_test

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/dispatcher"
	"github.com/DevSoft-LK/sorty-cli/internal/command/handlers"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
)

func TestCommandSession(t *testing.T) {
	r := registry.New()
	if err := handlers.RegisterBuiltins(r); err != nil {
		t.Fatal(err)
	}
	d := dispatcher.New(r)
	ctx := context.Background()
	for _, input := range []string{"unknown-command", "echo 'open", "help a b", "cls now", "quit now", "version extra", "help missing"} {
		got := d.Execute(ctx, input)
		if got.Status != command.StatusError || got.Message == "" || got.Action != command.ActionNone {
			t.Errorf("%q: %+v", input, got)
		}
	}
	got := d.Execute(ctx, "  EcHo 'University  Documents' 'Report 01.pdf'  ")
	if !reflect.DeepEqual(got, command.Info("University  Documents Report 01.pdf")) {
		t.Fatalf("recovery failed: %+v", got)
	}
	details := d.Execute(ctx, "? CLS")
	if details.Status != command.StatusInfo || details.Message != "clear" || !strings.Contains(strings.Join(details.Lines, " "), "Usage: clear") {
		t.Fatalf("nested aliases: %+v", details)
	}
	for _, tc := range []struct {
		alias, name string
		action      command.Action
	}{
		{"?", "help", command.ActionNone}, {"CLS", "clear", command.ActionClear}, {"Quit", "exit", command.ActionExit},
	} {
		got := d.Execute(ctx, tc.alias)
		if got.Status != command.StatusInfo || got.Action != tc.action || !reflect.DeepEqual(got, d.Execute(ctx, tc.name)) {
			t.Errorf("%s: %+v", tc.alias, got)
		}
	}
}
