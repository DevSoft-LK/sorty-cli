package registry

import (
	"context"
	"sort"
	"strings"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
)

// Entry combines command metadata with its execution handler.
type Entry struct {
	Definition command.Definition
	Handler    command.Handler
	Complete   Completer
}

type Completer func(context.Context, string) []string

// Registry stores registered commands and their aliases.
type Registry struct {
	commands map[string]Entry
	aliases  map[string]string
}

// New creates an empty command registry.
func New() *Registry {
	return &Registry{
		commands: make(map[string]Entry),
		aliases:  make(map[string]string),
	}
}

// Register adds a command and its aliases to the registry.
func (r *Registry) Register(
	definition command.Definition,
	handler command.Handler,
) error {
	return r.RegisterWithCompletion(definition, handler, nil)
}

// RegisterWithCompletion binds argument suggestions to the same session as the handler.
func (r *Registry) RegisterWithCompletion(definition command.Definition, handler command.Handler, complete Completer) error {
	name := normalize(definition.Name)

	if !validName(name) {
		return command.NewError(
			command.ErrInvalidDefinition,
			name,
			"Invalid command name",
		)
	}

	if handler == nil {
		return command.NewError(
			command.ErrInvalidDefinition,
			name,
			"Command handler is required",
		)
	}

	if strings.TrimSpace(definition.Description) == "" ||
		strings.TrimSpace(definition.Usage) == "" ||
		strings.TrimSpace(string(definition.Category)) == "" {
		return command.NewError(
			command.ErrInvalidDefinition,
			name,
			"Command metadata is incomplete",
		)
	}

	if definition.MinArgs < 0 ||
		(definition.MaxArgs != command.UnlimitedArguments &&
			definition.MaxArgs < definition.MinArgs) {
		return command.NewError(
			command.ErrInvalidDefinition,
			name,
			"Invalid argument limits",
		)
	}

	if _, exists := r.commands[name]; exists {
		return command.NewError(
			command.ErrDuplicateCommand,
			name,
			"Command already registered",
		)
	}

	if _, exists := r.aliases[name]; exists {
		return command.NewError(
			command.ErrDuplicateCommand,
			name,
			"Command name conflicts with an existing alias",
		)
	}

	aliases := make([]string, 0, len(definition.Aliases))
	seen := make(map[string]struct{})

	// Validate every alias before modifying the registry.
	for _, rawAlias := range definition.Aliases {
		alias := normalize(rawAlias)

		if !validName(alias) || alias == name {
			return command.NewError(
				command.ErrInvalidDefinition,
				name,
				"Invalid alias: "+alias,
			)
		}

		if _, exists := seen[alias]; exists {
			return command.NewError(
				command.ErrDuplicateAlias,
				name,
				"Repeated alias: "+alias,
			)
		}

		if _, exists := r.commands[alias]; exists {
			return command.NewError(
				command.ErrDuplicateAlias,
				name,
				"Alias conflicts with a command: "+alias,
			)
		}

		if _, exists := r.aliases[alias]; exists {
			return command.NewError(
				command.ErrDuplicateAlias,
				name,
				"Alias already registered: "+alias,
			)
		}

		seen[alias] = struct{}{}
		aliases = append(aliases, alias)
	}

	definition.Name = name
	definition.Aliases = aliases

	r.commands[name] = Entry{
		Definition: definition,
		Handler:    handler,
		Complete:   complete,
	}

	for _, alias := range aliases {
		r.aliases[alias] = name
	}

	return nil
}

// Lookup finds a command by its name or alias.
func (r *Registry) Lookup(name string) (Entry, bool) {
	name = normalize(name)

	if canonicalName, exists := r.aliases[name]; exists {
		name = canonicalName
	}

	entry, exists := r.commands[name]

	if !exists {
		return Entry{}, false
	}

	entry.Definition = cloneDefinition(entry.Definition)

	return entry, true
}

// Exists reports whether a command name or alias is registered.
func (r *Registry) Exists(name string) bool {
	_, exists := r.Lookup(name)
	return exists
}

// List returns all registered command definitions,
// sorted alphabetically by their canonical names.
func (r *Registry) List() []command.Definition {
	definitions := make(
		[]command.Definition,
		0,
		len(r.commands),
	)

	for _, entry := range r.commands {
		definitions = append(
			definitions,
			cloneDefinition(entry.Definition),
		)
	}

	sort.Slice(definitions, func(i, j int) bool {
		return definitions[i].Name < definitions[j].Name
	})

	return definitions
}

// Count returns the number of registered commands.
// Aliases are not counted as separate commands.
func (r *Registry) Count() int {
	return len(r.commands)
}

// normalize converts command names to their canonical form.
func normalize(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// validName checks whether a command name or alias is valid.
func validName(name string) bool {
	if name == "?" {
		return true
	}

	if name == "" {
		return false
	}

	for i, character := range name {
		isLetter := character >= 'a' && character <= 'z'
		isDigit := character >= '0' && character <= '9'

		if i == 0 {
			if !isLetter {
				return false
			}

			continue
		}

		if !isLetter && !isDigit && character != '-' {
			return false
		}
	}

	return true
}

// cloneDefinition prevents callers from modifying stored aliases.
func cloneDefinition(
	definition command.Definition,
) command.Definition {
	definition.Aliases = append(
		[]string(nil),
		definition.Aliases...,
	)

	return definition
}
