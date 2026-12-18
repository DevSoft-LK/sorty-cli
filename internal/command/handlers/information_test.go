package handlers_test

import (
	"context"
	"strings"
	"testing"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/handlers"
	"github.com/DevSoft-LK/sorty-cli/internal/config"
)

func TestVersionMetadata(t *testing.T) {
	got, err := handlers.Version(context.Background(), nil)
	if err != nil || got.Status != command.StatusInfo || got.Message != config.AppName+" v"+config.AppVersion || got.Action != command.ActionNone {
		t.Fatalf("%+v %v", got, err)
	}
}
func TestAboutMetadata(t *testing.T) {
	got, err := handlers.About(context.Background(), nil)
	if err != nil || got.Status != command.StatusInfo || got.Message != config.AppName {
		t.Fatalf("%+v %v", got, err)
	}
	const status = "● Virtual mode — prototype"
	if count := strings.Count(strings.Join(got.Lines, "\n"), status); count != 1 {
		t.Errorf("expected one virtual mode notice, got %d", count)
	}
	text := strings.Join(strings.Fields(strings.Join(got.Lines, " ")), " ")
	for _, part := range []string{config.AppTagline, "Version " + config.AppVersion, "Edition " + config.AppEdition, "Developer " + config.AppAuthor, "Filesystem " + config.AppMode, "License MIT"} {
		if !strings.Contains(text, part) {
			t.Errorf("missing %q in %q", part, text)
		}
	}
}
