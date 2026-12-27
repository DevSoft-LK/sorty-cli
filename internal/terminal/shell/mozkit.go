package shell

import (
	"os"
	"strings"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
)

func renderMozKit(result command.Result) string {
	plain := os.Getenv("NO_COLOR") != ""
	title := "[MK] " + result.Message
	if !plain {
		title = welcomeText("[MK]", "#53E4F2") + " " + accentStyle.Bold(true).Render(result.Message)
	}
	lines := []string{title}
	for i, line := range result.Lines {
		if !plain {
			switch {
			case i == 0:
				line = mutedStyle.Render(line)
			case strings.HasPrefix(line, "  "):
				fields := strings.SplitN(strings.TrimPrefix(line, "  "), "  ", 3)
				if len(fields) == 3 {
					line = "  " + accentStyle.Render(fields[0]) + "  " + welcomeText(fields[1], "#53E4F2") + "  " + fields[2]
				}
			}
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}
