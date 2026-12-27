package handlers

import (
	"context"
	"strings"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
)

// MoxyAI explains registered commands without calling their handlers.
func MoxyAI(r *registry.Registry) command.Handler {
	return func(ctx context.Context, args []string) (command.Result, error) {
		if err := ctx.Err(); err != nil {
			return command.Result{}, err
		}
		reply := command.Info("")
		reply.Hint = "Ask me how to sort files, list folders or undo a sort."
		words := strings.Fields(strings.NewReplacer("?", " ", "!", " ", ",", " ", ".", " ").Replace(strings.ToLower(strings.Join(args, " "))))
		if len(words) == 0 {
			return reply, nil
		}
		if len(words) == 1 {
			if entry, ok := r.Lookup(words[0]); ok {
				reply.Hint = entry.Definition.Description + ". Try: " + entry.Definition.Usage
				return reply, nil
			}
			if names := r.Suggest(words[0]); len(names) == 1 {
				reply.Hint = "Did you mean: " + names[0] + "? Try help " + names[0] + "."
				return reply, nil
			}
		}
		terms := " " + strings.Join(words, " ") + " "
		has := func(word string) bool { return strings.Contains(terms, " "+word+" ") }
		switch {
		case has("undo") || has("restore"):
			reply.Hint = "Use undo to reverse the last successful sort once."
		case has("conflict") || has("conflicts"):
			reply.Hint = "Use ls to check the destination for duplicate names. Sorting stays blocked until the conflict is resolved."
		case has("create") || has("make"):
			reply.Hint = "Try mkdir Notes for a folder or touch notes.txt for an empty file."
		case has("sort") || has("organize") || has("preview"):
			reply.Hint = "Try sot /Downloads to preview. Review the plan, then use organize --confirm or organize --cancel."
		case has("list") || has("show") || has("size"):
			reply.Hint = "Try ls for names or det for folder size and file categories."
		case has("download"):
			reply.Hint = "Try download notes.txt for a simulated download. Esc cancels."
		case has("where") || has("navigate"):
			reply.Hint = "Use pwd to see your folder and cd /Downloads to change folders."
		}
		return reply, nil
	}
}
