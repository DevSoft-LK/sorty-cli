package shell

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"github.com/DevSoft-LK/sorty-cli/internal/config"
)

func Run() error {
	fmt.Println(titleStyle.Render(`
  ____             _
 / ___|  ___  _ __| |_ _   _
 \___ \ / _ \| '__| __| | | |
  ___) | (_) | |  | |_| |_| |
 |____/ \___/|_|   \__|\__, |
                       |___/
`))

	fmt.Println(accentStyle.Render(config.AppTagline))
	fmt.Println()

	fmt.Printf(
		"%s v%s · %s\n",
		config.AppName,
		config.AppVersion,
		config.AppAuthor,
	)

	fmt.Println(mutedStyle.Render(config.AppEdition))
	fmt.Println()
	fmt.Println(successStyle.Render("● Virtual mode — prototype"))
	fmt.Println(mutedStyle.Render("Type help to discover available commands."))
	fmt.Println()

	model := NewModel()
	model.input.Focus()

	program := tea.NewProgram(model)

	_, err := program.Run()

	return err
}
