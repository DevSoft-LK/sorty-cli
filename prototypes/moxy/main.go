// Run from the SortyCLI root with go run ./prototypes/moxy.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
)

func main() {
	forceSixel := flag.Bool("sixel", false, "force Sixel on a known compatible terminal")
	blocks := flag.Bool("blocks", false, "use Unicode blocks without Sixel")
	studio := flag.Bool("studio", false, "compare the original Studio artwork")
	flag.Parse()
	if err := run(*forceSixel, *blocks, *studio); err != nil {
		fmt.Fprintln(os.Stderr, "MoxyAI preview:", err)
		os.Exit(1)
	}
}

func loadStudio() (sheet, error) {
	data, err := os.ReadFile(studioPath)
	if err != nil {
		return sheet{}, fmt.Errorf("run from the SortyCLI root: %w", err)
	}
	return decodeSheet(data)
}

func protocolFor(program string, sixel, blocks bool) tea.ImageProtocol {
	if blocks {
		return tea.ImageProtocolHalfBlocks
	}
	if sixel {
		return tea.ImageProtocolSixel
	}
	// VS Code can advertise Sixel even when the image stays blank.
	if strings.EqualFold(program, "vscode") {
		return tea.ImageProtocolHalfBlocks
	}
	return tea.ImageProtocolAuto
}

func run(forceSixel, blocks, studio bool) error {
	frames := miniMoxy()
	if studio {
		var err error
		frames, err = loadStudio()
		if err != nil {
			return err
		}
	}
	m := model{src: frames, paused: os.Getenv("SORTY_REDUCE_MOTION") == "1"}
	protocol := protocolFor(os.Getenv("TERM_PROGRAM"), forceSixel, blocks)
	_, err := tea.NewProgram(m, tea.WithImageProtocol(protocol)).Run()
	return err
}
