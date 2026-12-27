package shell

import "github.com/DevSoft-LK/sorty-cli/internal/command"

func reactionFor(result command.Result) string {
	switch result.Status {
	case command.StatusError:
		if result.Code == command.ErrUnknownCommand {
			return "?"
		}
		if result.Code == command.ErrInvalidArguments {
			return "!"
		}
		return "✕"
	case command.StatusWarning, command.StatusCancelled:
		return "!"
	case command.StatusSuccess:
		return "✓"
	}
	return ""
}

var marks = map[string][]string{
	"?": {" ▄███▄ ", "██   ██", "    ▄█▀", "   ██  ", "   ▀▀  ", "   ██  "},
	"!": {"  ███  ", "  ███  ", "  ███  ", "  ▀█▀  ", "       ", "  ▀█▀  "},
	"✓": {"      ▄", "     ██", "    ██ ", "▄  ██  ", "▀███   ", " ▀▀    "},
	"✕": {"██   ██", " ██ ██ ", "  ███  ", "  ███  ", " ██ ██ ", "██   ██"},
}
