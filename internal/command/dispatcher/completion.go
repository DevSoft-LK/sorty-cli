package dispatcher

import (
	"context"
	"sort"
	"strings"
	"unicode"

	"github.com/DevSoft-LK/sorty-cli/internal/command/parser"
)

// Completion replaces the token under the cursor. Positions count runes.
type Completion struct {
	Text   string
	Cursor int
}

func (d *Dispatcher) Complete(ctx context.Context, input string, cursor int) []Completion {
	line := []rune(input)
	if cursor < 0 || cursor > len(line) || ctx.Err() != nil {
		return nil
	}
	start, end, prefix := parser.CompletionToken(line, cursor)
	before, after := string(line[:start]), string(line[end:])
	first := strings.TrimSpace(before) == ""
	var matches []string
	if !first {
		inv, err := parser.Parse(before)
		if err != nil || len(inv.Args) != 0 {
			return nil
		}
		entry, ok := d.registry.Lookup(inv.Name)
		if !ok {
			return nil
		}
		if entry.Definition.Name != "help" {
			if entry.Complete == nil {
				return nil
			}
			matches = entry.Complete(ctx, prefix)
		} else {
			matches = d.commandNames(prefix)
		}
	} else {
		matches = d.commandNames(prefix)
		if len(matches) == 0 {
			matches = d.registry.Suggest(prefix)
		}
	}
	var result []Completion
	for _, match := range matches {
		token := match
		quoted := strings.IndexFunc(match, unicode.IsSpace) >= 0 || strings.ContainsRune(match, '\'')
		if quoted {
			token = `"` + match + `"`
		}
		if first && after == "" {
			token += " "
		}
		pos := len([]rune(before + token))
		if quoted && strings.HasSuffix(match, "/") {
			pos--
		}
		result = append(result, Completion{Text: before + token + after, Cursor: pos})
	}
	return result
}

func (d *Dispatcher) commandNames(prefix string) []string {
	prefix = strings.ToLower(prefix)
	var names []string
	for _, def := range d.registry.List() {
		for _, name := range append([]string{def.Name}, def.Aliases...) {
			if strings.HasPrefix(name, prefix) {
				names = append(names, name)
			}
		}
	}
	sort.Strings(names)
	return names
}
