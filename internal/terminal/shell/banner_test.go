package shell

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"

	"github.com/DevSoft-LK/sorty-cli/internal/config"
)

func TestFullBanner(t *testing.T) {
	banner := ansi.Strip(renderBanner(100))

	assert.Contains(t, banner, config.AppName)
	assert.Contains(t, banner, config.AppVersion)
	assert.Contains(t, banner, config.AppAuthor)
	assert.Contains(t, banner, config.AppTagline)
	assert.Contains(t, banner, config.AppEdition)
	assert.NotContains(t, banner, "Virtual mode")
	assert.Contains(t, banner, "Type help")
}

func TestCompactBanner(t *testing.T) {
	banner := ansi.Strip(renderBanner(45))

	assert.Contains(t, banner, config.AppName)
	assert.Contains(t, banner, config.AppVersion)
	assert.Contains(t, banner, config.AppTagline)
	assert.NotContains(t, banner, "Virtual mode")
	assert.NotContains(t, banner, config.AppEdition)
}

func TestMinimalBanner(t *testing.T) {
	banner := ansi.Strip(renderBanner(25))

	assert.Contains(t, banner, config.AppName)
	assert.NotContains(t, banner, config.AppTagline)
	assert.NotContains(t, banner, config.AppEdition)
	assert.NotContains(t, banner, "Virtual mode")
}

func TestBannerWidthBoundaries(t *testing.T) {
	tests := []struct {
		name    string
		width   int
		full    bool
		compact bool
	}{
		{"minimal", 34, false, false},
		{"compact lower boundary", 35, false, true},
		{"compact upper boundary", 59, false, true},
		{"full lower boundary", 60, true, false},
		{"wide terminal", 150, true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			banner := ansi.Strip(renderBanner(tt.width))

			if tt.full {
				assert.Contains(t, banner, config.AppEdition)
			} else {
				assert.NotContains(t, banner, config.AppEdition)
			}

			if tt.compact || tt.full {
				assert.Contains(t, banner, config.AppTagline)
			} else {
				assert.NotContains(t, banner, config.AppTagline)
			}
		})
	}
}

func TestBannerRespectsTerminalWidth(t *testing.T) {
	widths := []int{
		1, 5, 10, 20, 30,
		34, 35, 45, 59, 60,
		80, 100, 120, 200,
	}

	for _, width := range widths {
		banner := renderBanner(width)

		assert.LessOrEqual(
			t,
			lipgloss.Width(banner),
			width,
			"Banner exceeded terminal width %d",
			width,
		)
	}
}

func TestBannerHandlesZeroWidth(t *testing.T) {
	assert.NotPanics(t, func() {
		renderBanner(0)
	})
}

func TestBannerHandlesNegativeWidth(t *testing.T) {
	assert.NotPanics(t, func() {
		renderBanner(-10)
	})
}

func TestBannerIsDeterministic(t *testing.T) {
	first := renderBanner(80)
	second := renderBanner(80)

	assert.Equal(t, first, second)
}

func TestBannerRestoresAfterResize(t *testing.T) {
	original := renderBanner(100)

	renderBanner(45)
	renderBanner(20)

	restored := renderBanner(100)

	assert.Equal(t, original, restored)
}

func TestMinimalBannerFallback(t *testing.T) {
	banner := ansi.Strip(renderBanner(1))

	assert.Equal(t, "S", banner)
}
