package main

import (
	"os"
	_ "time/tzdata" // embed the timezone database for the distroless image

	"github.com/alienpingu/lacard/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
