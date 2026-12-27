package handlers

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"unicode"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
	"github.com/DevSoft-LK/sorty-cli/internal/filesystem"
	"github.com/DevSoft-LK/sorty-cli/internal/organization"
)

// Each shell owns a working directory, even when shells share a store.
type session struct {
	store   filesystem.Store
	cwd     string
	pending *filesystem.MoveBatch
}

func RegisterFilesystem(r *registry.Registry, store filesystem.Store) error {
	s := &session{store: store, cwd: "/"}
	for _, spec := range []struct {
		name, usage, description string
		min, max                 int
	}{
		{"ls", "ls [path]", "List virtual files and folders", 0, 1},
		{"mozkit", "mozkit", "Inspect pending sort actions in a MozKit-inspired overview", 0, 0},
		{"download", "download <name>", "Simulate a download into /Downloads (Esc cancels)", 1, 1},
		{"det", "det [path]", "Show folder size and file categories", 0, 1},
		{"sot", "sot [path]", "Preview sorting and conflicts without moving files", 0, 1},
		{"organize", "organize [--confirm|--cancel]", "Review, confirm or cancel the last sorting preview", 0, 1},
		{"undo", "undo", "Restore files from the last successful sort", 0, 0},
		{"pwd", "pwd", "Show the current virtual folder", 0, 0},
		{"cd", "cd <path>", "Change the current virtual folder", 1, 1},
		{"mkdir", "mkdir <path>", "Create a virtual folder", 1, 1},
		{"touch", "touch <path>", "Create an empty virtual file", 1, 1},
		{"cat", "cat <file>", "Display virtual text content", 1, 1},
	} {
		def := command.Definition{Name: spec.name, Usage: spec.usage, Description: spec.description, Category: command.CategoryFilesystem, MinArgs: spec.min, MaxArgs: spec.max}
		if spec.name == "download" || spec.name == "mozkit" {
			def.Category = command.CategoryChallenge
		}
		if spec.name == "det" {
			def.Aliases = []string{"details"}
		}
		if spec.name == "sot" || spec.name == "organize" || spec.name == "undo" {
			def.Category = command.CategoryOrganization
		}
		if spec.name == "sot" {
			def.Aliases = []string{"preview"}
		}
		var complete registry.Completer
		switch spec.name {
		case "cd", "ls", "det", "sot", "mkdir", "touch", "cat":
			complete = s.pathMatches(spec.name == "cat")
		}
		if err := r.RegisterWithCompletion(def, s.handler(spec.name), complete); err != nil {
			return err
		}
	}
	return nil
}

func (s *session) pathMatches(includeFiles bool) registry.Completer {
	return func(ctx context.Context, prefix string) []string {
		base, leaf := path.Split(prefix)
		parent := base
		if parent == "" {
			parent = "."
		}
		dir, err := filesystem.ResolvePath(s.cwd, parent)
		if err != nil {
			return nil
		}
		nodes, err := s.store.List(ctx, dir)
		if err != nil {
			return nil
		}
		var matches []string
		length := len([]rune(leaf))
		for _, node := range nodes {
			if !includeFiles && !node.IsDirectory() {
				continue
			}
			name := []rune(node.Name)
			if len(name) < length || !strings.EqualFold(string(name[:length]), leaf) {
				continue
			}
			match := base + node.Name
			if node.IsDirectory() {
				match += "/"
			}
			matches = append(matches, match)
		}
		return matches
	}
}

func (s *session) handler(name string) command.Handler {
	return func(ctx context.Context, args []string) (command.Result, error) {
		input := "."
		if len(args) > 0 {
			input = args[0]
		}
		result, err := s.execute(ctx, name, input)
		if err == nil {
			return result, nil
		}
		message := "Virtual filesystem operation failed."
		var problem *filesystem.FileSystemError
		if errors.As(err, &problem) {
			message = problem.Error()
		}
		return command.Result{}, command.WrapError(command.ErrExecutionFailed, name, message, err)
	}
}

func (s *session) execute(ctx context.Context, name, input string) (command.Result, error) {
	if err := ctx.Err(); err != nil {
		return command.Result{}, err
	}
	if name == "pwd" {
		return command.Info(s.cwd), nil
	}
	if name == "mozkit" {
		return mozkitOverview(s.pending), nil
	}
	if name == "download" {
		return s.download(ctx, input)
	}
	if name == "organize" {
		return s.organize(ctx, input)
	}
	if name == "undo" {
		restored, err := s.store.UndoSort(ctx)
		if err != nil {
			return command.Result{}, err
		}
		if restored.Restored == 0 {
			return command.Info("No sort to undo."), nil
		}
		s.pending = nil
		r := command.Success(fmt.Sprintf("Restored %s   Files %d   Empty folders removed %d", restored.Dir, restored.Restored, len(restored.RemovedFolders)))
		for _, folder := range restored.RemovedFolders {
			if s.cwd == folder {
				s.cwd = restored.Dir
				r.Lines = append(r.Lines, "Current folder  "+s.cwd)
			}
		}
		r.Hint = "I returned the sorted files to their original folder."
		return r, nil
	}
	if name == "sot" {
		s.pending = nil
	}
	full, err := filesystem.ResolvePath(s.cwd, input)
	if err != nil {
		return command.Result{}, err
	}
	switch name {
	case "det", "sot":
		dir, err := s.store.DirectoryPath(ctx, full)
		if err != nil {
			return command.Result{}, err
		}
		nodes, err := s.store.List(ctx, dir)
		if err != nil {
			return command.Result{}, err
		}
		if name == "sot" {
			plan, err := organization.Preview(ctx, s.store, dir, nodes)
			if err != nil {
				return command.Result{}, err
			}
			return s.previewResult(dir, nodes, plan), nil
		}
		d := organization.Inspect(nodes)
		hint := "This folder is empty."
		switch {
		case len(d.Groups) > 1:
			hint = fmt.Sprintf("I can group these files into %d categories.", len(d.Groups))
		case len(d.Groups) == 1:
			hint = "I can group these files into one folder."
		case d.Folders > 0:
			hint = "Only folders here. Try det on a subfolder."
		}
		return command.Result{Status: command.StatusInfo, Message: dir, Details: d, Hint: hint}, nil
	case "cd":
		dir, err := s.store.DirectoryPath(ctx, full)
		if err != nil {
			return command.Result{}, err
		}
		s.cwd = dir
		s.pending = nil
		return command.Info(dir), nil
	case "mkdir", "touch":
		// Reject a navigation token as the new name before using the resolved path.
		_, leaf := path.Split(input)
		if err := filesystem.ValidateName(leaf); err != nil {
			return command.Result{}, err
		}
		if name == "mkdir" {
			_, err = s.store.Mkdir(ctx, full)
		} else {
			_, err = s.store.CreateFile(ctx, full, nil)
		}
		if err != nil {
			return command.Result{}, err
		}
		return command.Success("Created " + full), nil
	case "cat":
		data, err := s.store.ReadFile(ctx, full)
		if err != nil {
			return command.Result{}, err
		}
		// File bytes must never become terminal escape sequences.
		text := strings.Map(func(r rune) rune {
			if unicode.IsControl(r) && r != '\n' && r != '\t' {
				return '�'
			}
			return r
		}, strings.ReplaceAll(string(data), "\r\n", "\n"))
		return command.Info(text), nil
	case "ls":
		nodes, err := s.store.List(ctx, full)
		if err != nil {
			return command.Result{}, err
		}
		if len(nodes) == 0 {
			return command.Info("Empty folder."), nil
		}
		lines := make([]string, 0, len(nodes))
		for _, n := range nodes {
			if n.IsDirectory() {
				lines = append(lines, n.Name+"/")
			} else {
				lines = append(lines, fmt.Sprintf("%s  (%d B)", n.Name, n.Size))
			}
		}
		return command.Result{Status: command.StatusInfo, Lines: lines}, nil
	}
	return command.Result{}, fmt.Errorf("unsupported filesystem command %q", name)
}
