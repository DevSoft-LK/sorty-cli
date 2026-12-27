package dispatcher_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
	"github.com/DevSoft-LK/sorty-cli/internal/command/dispatcher"
	"github.com/DevSoft-LK/sorty-cli/internal/command/registry"
)

func withHandler(t *testing.T, h command.Handler) *dispatcher.Dispatcher {
	t.Helper()
	r := registry.New()
	d := command.Definition{Name: "run", Description: "Run task", Usage: "run TASK", Category: command.CategoryUtility, MinArgs: 1, MaxArgs: 1}
	if err := r.Register(d, h); err != nil {
		t.Fatal(err)
	}
	return dispatcher.New(r)
}
func TestDispatchRejectsBeforeExecution(t *testing.T) {
	d := withHandler(t, func(context.Context, []string) (command.Result, error) {
		t.Fatal("unexpected handler call")
		return command.Result{}, nil
	})
	for input, reason := range map[string]string{"": "No command", "run 'unfinished": "Unclosed", "missing": "Unknown command", "run": "Usage: run TASK", "run a b": "Usage: run TASK"} {
		got := d.Execute(context.Background(), input)
		if got.Status != command.StatusError || got.Action != command.ActionNone || !strings.Contains(got.Message, reason) {
			t.Errorf("%q: %+v", input, got)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := d.Execute(ctx, "run task"); got.Status != command.StatusCancelled {
		t.Fatalf("%+v", got)
	}
}
func TestMissingRegistry(t *testing.T) {
	got := dispatcher.New(nil).Execute(context.Background(), "run")
	if got.Status != command.StatusError || !strings.Contains(got.Message, "registry") {
		t.Fatalf("%+v", got)
	}
}
func TestDispatchPreservesContextAndResult(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	want := command.Result{Status: command.StatusWarning, Message: "check", Lines: []string{"one", "two"}, Action: command.ActionClear}
	calls := 0
	d := withHandler(t, func(c context.Context, args []string) (command.Result, error) {
		calls++
		if c != ctx || len(args) != 1 || args[0] != "My Task" {
			t.Fatalf("wrong context or args %q", args)
		}
		return want, nil
	})
	got := d.Execute(ctx, "RUN 'My Task'")
	if calls != 1 || !reflect.DeepEqual(got, want) {
		t.Fatalf("calls %d, result %+v", calls, got)
	}
}
func TestHandlerErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want command.Result
	}{
		{"cancel", fmt.Errorf("wrapped: %w", context.Canceled), command.Cancelled("Command cancelled.")},
		{"deadline", context.DeadlineExceeded, command.Cancelled("Command timed out.")},
		{"user abort", command.NewError(command.ErrCancelled, "run", "Stopped"), command.Cancelled("run: Stopped")},
		{"known failure", command.WrapError(command.ErrExecutionFailed, "run", "Failed", errors.New("private")), command.Result{Code: command.ErrExecutionFailed, Status: command.StatusError, Message: "run: Failed"}},
		{"internal error", errors.New("private"), command.Failure("An unexpected error occurred while executing the command.")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := withHandler(t, func(context.Context, []string) (command.Result, error) {
				return command.Result{Action: command.ActionExit}, tc.err
			})
			got := d.Execute(context.Background(), "run job")
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
