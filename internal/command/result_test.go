package command_test

import (
	"reflect"
	"testing"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
)

func TestResultConstructors(t *testing.T) {
	for _, tc := range []struct {
		makeResult func(string) command.Result
		status     command.ResultStatus
	}{
		{command.Info, command.StatusInfo}, {command.Success, command.StatusSuccess}, {command.Failure, command.StatusError}, {command.Warning, command.StatusWarning}, {command.Cancelled, command.StatusCancelled},
	} {
		t.Run(string(tc.status), func(t *testing.T) {
			for _, message := range []string{"", "  ✓ Sorty\nsecond line  "} {
				got := tc.makeResult(message)
				want := command.Result{Status: tc.status, Message: message, Action: command.ActionNone}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("got %#v, want %#v", got, want)
				}
			}
		})
	}
}
