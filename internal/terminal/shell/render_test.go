package shell

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"

	"github.com/DevSoft-LK/sorty-cli/internal/command"
)

func TestRenderResultSuccess(t *testing.T) {
	result := command.Result{
		Status:  command.StatusSuccess,
		Message: "Operation completed",
	}

	rendered := renderResult(result)

	assert.Equal(
		t,
		successStyle.Render(result.Message),
		rendered,
	)
}

func TestRenderResultWarning(t *testing.T) {
	result := command.Result{
		Status:  command.StatusWarning,
		Message: "File already exists",
	}

	rendered := renderResult(result)

	assert.Equal(
		t,
		warningStyle.Render(result.Message),
		rendered,
	)
}

func TestRenderResultError(t *testing.T) {
	result := command.Result{
		Status:  command.StatusError,
		Message: "Operation failed",
	}

	rendered := renderResult(result)

	assert.Equal(
		t,
		errorStyle.Render(result.Message),
		rendered,
	)
}

func TestRenderResultCancelled(t *testing.T) {
	result := command.Result{
		Status:  command.StatusCancelled,
		Message: "Operation cancelled",
	}

	rendered := renderResult(result)

	assert.Equal(
		t,
		mutedStyle.Render(result.Message),
		rendered,
	)
}

func TestRenderResultInfo(t *testing.T) {
	result := command.Result{
		Status:  command.StatusInfo,
		Message: "Sorty CLI",
	}

	assert.Equal(
		t,
		"Sorty CLI",
		renderResult(result),
	)
}

func TestRenderResultEmpty(t *testing.T) {
	result := command.Result{}

	assert.Empty(t, renderResult(result))
}

func TestRenderResultEmptyMessage(t *testing.T) {
	result := command.Result{
		Status:  command.StatusSuccess,
		Message: "",
	}

	assert.Empty(t, renderResult(result))
}

func TestRenderResultLinesOnly(t *testing.T) {
	result := command.Result{
		Lines: []string{
			"First line",
			"Second line",
			"Third line",
		},
	}

	assert.Equal(
		t,
		"First line\nSecond line\nThird line",
		renderResult(result),
	)
}

func TestRenderResultMessageWithLines(t *testing.T) {
	result := command.Result{
		Status:  command.StatusInfo,
		Message: "Available commands",
		Lines: []string{
			"help",
			"about",
			"version",
		},
	}

	assert.Equal(
		t,
		"Available commands\nhelp\nabout\nversion",
		renderResult(result),
	)
}

func TestRenderResultPreservesBlankLines(t *testing.T) {
	result := command.Result{
		Status:  command.StatusInfo,
		Message: "Sorty CLI",
		Lines: []string{
			"",
			"Everything in its place.",
			"",
			"Virtual mode",
		},
	}

	assert.Equal(
		t,
		"Sorty CLI\n\nEverything in its place.\n\nVirtual mode",
		renderResult(result),
	)
}

func TestRenderResultPreservesLineOrder(t *testing.T) {
	result := command.Result{
		Lines: []string{
			"Zebra",
			"Apple",
			"Banana",
		},
	}

	assert.Equal(
		t,
		"Zebra\nApple\nBanana",
		renderResult(result),
	)
}

func TestRenderResultPreservesDuplicateLines(t *testing.T) {
	result := command.Result{
		Lines: []string{
			"File",
			"File",
			"File",
		},
	}

	assert.Equal(
		t,
		"File\nFile\nFile",
		renderResult(result),
	)
}

func TestRenderResultUnicode(t *testing.T) {
	result := command.Result{
		Status:  command.StatusInfo,
		Message: "✓ Success",
		Lines: []string{
			"⚠ Warning",
			"✗ Error",
			"● Virtual mode",
			"ආයුබෝවන්",
		},
	}

	rendered := renderResult(result)

	assert.Contains(t, rendered, "✓ Success")
	assert.Contains(t, rendered, "⚠ Warning")
	assert.Contains(t, rendered, "✗ Error")
	assert.Contains(t, rendered, "● Virtual mode")
	assert.Contains(t, rendered, "ආයුබෝවන්")
}

func TestRenderResultPreservesIndentation(t *testing.T) {
	result := command.Result{
		Lines: []string{
			"Documents",
			"    report.pdf",
			"    notes.txt",
		},
	}

	assert.Equal(
		t,
		"Documents\n    report.pdf\n    notes.txt",
		renderResult(result),
	)
}

func TestRenderResultPreservesFilePaths(t *testing.T) {
	result := command.Result{
		Status:  command.StatusInfo,
		Message: "/Downloads/Documents/report.pdf",
	}

	assert.Equal(
		t,
		"/Downloads/Documents/report.pdf",
		renderResult(result),
	)
}

func TestRenderResultSpecialCharacters(t *testing.T) {
	result := command.Result{
		Status:  command.StatusInfo,
		Message: "File (1) [2026] #01 @ 50%.pdf",
	}

	assert.Equal(
		t,
		result.Message,
		renderResult(result),
	)
}

func TestRenderResultStyledMessageWithLines(t *testing.T) {
	result := command.Result{
		Status:  command.StatusSuccess,
		Message: "Organization completed",
		Lines: []string{
			"Moved: 10",
			"Skipped: 2",
			"Errors: 0",
		},
	}

	rendered := ansi.Strip(renderResult(result))

	assert.Equal(
		t,
		"Organization completed\nMoved: 10\nSkipped: 2\nErrors: 0",
		rendered,
	)
}

func TestRenderResultDoesNotAddTrailingNewline(t *testing.T) {
	result := command.Result{
		Status:  command.StatusInfo,
		Message: "Hello",
		Lines: []string{
			"World",
		},
	}

	assert.Equal(
		t,
		"Hello\nWorld",
		renderResult(result),
	)
}

func TestRenderResultDoesNotModifyOriginal(t *testing.T) {
	result := command.Result{
		Status:  command.StatusSuccess,
		Message: "Completed",
		Lines: []string{
			"First",
			"Second",
		},
	}

	originalLines := append([]string(nil), result.Lines...)

	renderResult(result)

	assert.Equal(t, "Completed", result.Message)
	assert.Equal(t, originalLines, result.Lines)
}

func TestRenderResultDeterministic(t *testing.T) {
	result := command.Result{
		Status:  command.StatusWarning,
		Message: "Duplicate detected",
		Lines: []string{
			"report.pdf",
			"report (1).pdf",
		},
	}

	first := renderResult(result)
	second := renderResult(result)

	assert.Equal(t, first, second)
}
