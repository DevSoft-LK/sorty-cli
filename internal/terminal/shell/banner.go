package shell

import (
	"fmt"
	"os"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/DevSoft-LK/sorty-cli/internal/config"
)

const fullBannerWidth = 60

// renderBanner generates a responsive startup banner.
func renderBanner(width, height int) string {
	width = max(1, width)

	switch {
	case width < 35:
		return renderMinimalBanner(width)

	case width < fullBannerWidth:
		return renderCompactBanner(width)

	default:
		return renderFullBanner(width, height, 0, moxyRest)
	}
}

// renderFullBanner displays the complete Sorty branding.
func renderFullBanner(width, height, frame int, pose moxyPose) string {
	return bannerWithMark(width, pose, renderWordmark(frame))
}

func bannerWithMark(width int, pose moxyPose, mark string) string {
	metadata := lipgloss.JoinVertical(lipgloss.Center,
		welcomeText(config.AppTagline, "#E6EAFF"),
		"",
		welcomeText(fmt.Sprintf("%s v%s · %s", config.AppName, config.AppVersion, config.AppAuthor), "#C29AFF"),
		mutedStyle.Render(config.AppEdition),
		mutedStyle.Render("Type help for available commands."),
	)
	if os.Getenv("NO_COLOR") != "" {
		banner := lipgloss.JoinVertical(lipgloss.Center, "", mark, "", metadata)
		return lipgloss.PlaceHorizontal(width, lipgloss.Center, banner)
	}

	right := lipgloss.JoinVertical(lipgloss.Center, mark, "", "", metadata)
	// Keep at least one column between Moxy and the text.

	available := width - lipgloss.Width(right)
	avatar := bannerMoxy(available-1, pose)
	gap := min(3, available-lipgloss.Width(avatar[0]))
	banner := lipgloss.JoinHorizontal(lipgloss.Center,
		strings.Join(avatar, "\n"), strings.Repeat(" ", gap), right)
	return lipgloss.PlaceHorizontal(width, lipgloss.Center, banner)
}

func bannerMoxy(width int, pose moxyPose) []string {
	if width >= 32 {
		return miniFrames()[1][pose]
	}
	return miniFrames()[0][pose]
}
func welcomeText(text, color string) string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(text)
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
