package registry_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
)

func sampleDefinition(name string, aliases ...string) command.Definition {
	return command.Definition{Name: name, Description: "List items", Usage: "list", Category: command.CategoryUtility, Aliases: aliases}
}
func noop(context.Context, []string) (command.Result, error) { return command.Info("ok"), nil }

func TestRegistryNormalizationAndIsolation(t *testing.T) {
	r := registry.New()
	d := sampleDefinition(" LIST-2 ", " LS ", "?")
	if err := r.Register(d, noop); err != nil {
		t.Fatal(err)
	}
	d.Aliases[0] = "changed"
	for _, name := range []string{"list-2", " LS ", "?"} {
		entry, found := r.Lookup(name)
		if !found || entry.Definition.Name != "list-2" || !reflect.DeepEqual(entry.Definition.Aliases, []string{"ls", "?"}) {
			t.Fatalf("%s: %#v", name, entry)
		}
		entry.Definition.Aliases[0] = "changed"
	}
	r.List()[0].Aliases[0] = "changed"
	if r.Count() != 1 || !r.Exists("ls") || r.Exists("changed") || r.List()[0].Aliases[0] != "ls" {
		t.Fatal("alias metadata leaked")
	}
}
func TestSortedCanonicalList(t *testing.T) {
	r := registry.New()
	for _, name := range []string{"z", "b", "a"} {
		if err := r.Register(sampleDefinition(name, name+"2"), noop); err != nil {
			t.Fatal(err)
		}
	}
	list := r.List()
	if len(list) != 3 || list[0].Name != "a" || list[1].Name != "b" || list[2].Name != "z" {
		t.Fatalf("unexpected list %v", list)
	}
}
func TestInvalidRegistration(t *testing.T) {
	for name, edit := range map[string]func(*command.Definition){
		"empty":            func(d *command.Definition) { d.Name = " " },
		"digit":            func(d *command.Definition) { d.Name = "1a" },
		"punctuation":      func(d *command.Definition) { d.Name = "a_b" },
		"description":      func(d *command.Definition) { d.Description = " " },
		"usage":            func(d *command.Definition) { d.Usage = "" },
		"category":         func(d *command.Definition) { d.Category = "" },
		"negative minimum": func(d *command.Definition) { d.MinArgs = -1 },
		"reversed range":   func(d *command.Definition) { d.MinArgs = 2; d.MaxArgs = 1 },
		"invalid maximum":  func(d *command.Definition) { d.MaxArgs = -2 },
		"self alias":       func(d *command.Definition) { d.Aliases = []string{" LIST "} },
		"invalid alias":    func(d *command.Definition) { d.Aliases = []string{"bad!"} },
		"missing handler":  nil,
	} {
		t.Run(name, func(t *testing.T) {
			r := registry.New()
			d := sampleDefinition("list")
			var h command.Handler = noop
			if edit == nil {
				h = nil
			} else {
				edit(&d)
			}
			err := r.Register(d, h)
			var e *command.CommandError
			if !errors.As(err, &e) || e.Code != command.ErrInvalidDefinition || r.Count() != 0 {
				t.Fatalf("invalid registration: %v, %v", err, r.List())
			}
		})
	}
}
func TestRegistrationConflictsAreAtomic(t *testing.T) {
	for _, tc := range []struct {
		name string
		d    command.Definition
		code command.ErrorCode
	}{
		{"existing command", sampleDefinition(" LIST "), command.ErrDuplicateCommand},
		{"existing alias", sampleDefinition("LS"), command.ErrDuplicateCommand},
		{"repeated alias", sampleDefinition("read", "new", " NEW "), command.ErrDuplicateAlias},
		{"alias shadows name", sampleDefinition("read", "new", "List"), command.ErrDuplicateAlias},
		{"alias shadows alias", sampleDefinition("read", "new", "ls"), command.ErrDuplicateAlias},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := registry.New()
			if err := r.Register(sampleDefinition("list", "ls"), noop); err != nil {
				t.Fatal(err)
			}
			before := r.List()
			err := r.Register(tc.d, noop)
			var e *command.CommandError
			if !errors.As(err, &e) || e.Code != tc.code || !reflect.DeepEqual(before, r.List()) || r.Exists("new") || !r.Exists("ls") {
				t.Fatalf("error %v, registry %v", err, r.List())
			}
		})
	}
}
