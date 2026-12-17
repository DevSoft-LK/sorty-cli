package shell

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/DevSoft-LK/sorty-cli/internal/config"
)

const sortyLogo = `
 ____             _
/ ___|  ___  _ __| |_ _   _
\___ \ / _ \| '__| __| | | |
 ___) | (_) | |  | |_| |_| |
|____/ \___/|_|   \__|\__, |
                     |___/
`

// renderBanner generates a responsive startup banner.
func renderBanner(width int) string {
	width = max(1, width)

	switch {
	case width < 35:
		return renderMinimalBanner(width)

	case width < 60:
		return renderCompactBanner(width)

	default:
		return renderFullBanner(width)
	}
}

// renderFullBanner displays the complete Sorty branding.
func renderFullBanner(width int) string {
	logo := titleStyle.Render(
		strings.Trim(sortyLogo, "\n"),
	)

	metadata := lipgloss.JoinVertical(
		lipgloss.Center,

		accentStyle.Render(config.AppTagline),

		"",

		fmt.Sprintf(
			"%s v%s · %s",
			config.AppName,
			config.AppVersion,
			config.AppAuthor,
		),

		mutedStyle.Render(config.AppEdition),

		successStyle.Render("● Virtual mode — prototype"),

		mutedStyle.Render(
			"Type help for available commands.",
		),
	)

	banner := lipgloss.JoinVertical(
		lipgloss.Center,
		logo,
		"",
		metadata,
	)

	return lipgloss.PlaceHorizontal(
		width,
		lipgloss.Center,
		banner,
	)
}

// renderCompactBanner displays essential application details.
func renderCompactBanner(width int) string {
	banner := lipgloss.JoinVertical(
		lipgloss.Center,

		titleStyle.Render(config.AppName),

		accentStyle.Render(config.AppTagline),

		"",

		mutedStyle.Render(
			"v"+config.AppVersion+" · "+config.AppAuthor,
		),

		successStyle.Render("● Virtual mode"),

		mutedStyle.Render("Type help for commands."),
	)

	return lipgloss.PlaceHorizontal(
		width,
		lipgloss.Center,
		banner,
	)
}

// renderMinimalBanner supports narrow terminals.
func renderMinimalBanner(width int) string {
	name := config.AppName

	if width < lipgloss.Width(name) {
		name = "Sorty"
	}

	if width < lipgloss.Width(name) {
		name = "S"
	}

	return lipgloss.PlaceHorizontal(
		width,
		lipgloss.Center,
		titleStyle.Render(name),
	)
}
