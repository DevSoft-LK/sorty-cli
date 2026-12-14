package main

import (
	"fmt"
	"os"

	"github.com/DevSoft-LK/sorty-cli/internal/app/bootstrap"
)

func main() {
	if err := bootstrap.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Sorty: %v\n", err)
		os.Exit(1)
	}
}
