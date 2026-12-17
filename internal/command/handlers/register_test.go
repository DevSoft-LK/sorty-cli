package handlers_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/handlers"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
)

func builtinRegistry(t *testing.T) *registry.Registry {
	t.Helper()
	r := registry.New()
	if err := handlers.RegisterBuiltins(r); err != nil {
		t.Fatal(err)
	}
	return r
}
func TestBuiltinDefinitions(t *testing.T) {
	r := builtinRegistry(t)
	for name, maxArgs := range map[string]int{"help": 1, "about": 0, "version": 0, "date": 0, "echo": command.UnlimitedArguments, "clear": 0, "exit": 0} {
		entry, ok := r.Lookup(name)
		d := entry.Definition
		if !ok || entry.Handler == nil || d.Name != name || d.Category != command.CategoryUtility || d.MinArgs != 0 || d.MaxArgs != maxArgs {
			t.Errorf("%s: %+v", name, d)
		}
	}
	for alias, name := range map[string]string{"?": "help", "cls": "clear", "quit": "exit"} {
		entry, ok := r.Lookup(alias)
		if !ok || entry.Definition.Name != name {
			t.Errorf("alias %q should resolve to %q", alias, name)
		}
	}
}
func TestRegisterBuiltinsTwice(t *testing.T) {
	r := builtinRegistry(t)
	before := r.List()
	err := handlers.RegisterBuiltins(r)
	var e *command.CommandError
	if !errors.As(err, &e) || e.Code != command.ErrDuplicateCommand || !reflect.DeepEqual(before, r.List()) {
		t.Fatalf("unexpected repeat registration: %v", err)
	}
}
func TestBuiltinCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := builtinRegistry(t)
	for _, d := range r.List() {
		t.Run(d.Name, func(t *testing.T) {
			entry, _ := r.Lookup(d.Name)
			got, err := entry.Handler(ctx, nil)
			if !errors.Is(err, context.Canceled) || !reflect.DeepEqual(got, command.Result{}) {
				t.Fatalf("result %+v, error %v", got, err)
			}
		})
	}
}
