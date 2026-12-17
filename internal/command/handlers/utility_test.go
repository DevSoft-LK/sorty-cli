package handlers_test

import (
	"context"
	"testing"
	"time"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/handlers"
)

func TestEchoArguments(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, ""}, {[]string{"A", "B"}, "A B"}, {[]string{"A  B", "", "C"}, "A  B  C"}, {[]string{"ආයුබෝවන්", "🦊"}, "ආයුබෝවන් 🦊"},
	} {
		got, err := handlers.Echo(context.Background(), tc.args)
		if err != nil || got.Status != command.StatusInfo || got.Message != tc.want {
			t.Errorf("%q: %+v %v", tc.args, got, err)
		}
	}
}
func TestDateLocalTime(t *testing.T) {
	const layout = "Monday, 02 January 2006 | 15:04:05 MST"
	before := time.Now()
	got, err := handlers.Date(context.Background(), nil)
	after := time.Now()
	if err != nil || got.Status != command.StatusInfo {
		t.Fatalf("%+v %v", got, err)
	}
	// Compare formatted values directly so numeric zone names like +0530 work.
	if got.Message != before.Format(layout) && got.Message != after.Format(layout) {
		t.Fatalf("unexpected local date %q", got.Message)
	}
}
func TestTerminalActions(t *testing.T) {
	for _, tc := range []struct {
		handler command.Handler
		action  command.Action
		message string
	}{
		{handlers.Clear, command.ActionClear, ""}, {handlers.Exit, command.ActionExit, "Goodbye from Sorty."},
	} {
		got, err := tc.handler(context.Background(), nil)
		if err != nil || got.Status != command.StatusInfo || got.Action != tc.action || got.Message != tc.message {
			t.Errorf("%+v %v", got, err)
		}
	}
}
