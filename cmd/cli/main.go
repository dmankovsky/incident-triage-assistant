package main

import (
	"fmt"
	"os"

	"github.com/dmankovsky/incident-triage-assistant/internal/cli"
)

// Version information (can be set at build time)
var (
	Version   = "dev"
	GitCommit = "unknown"
	BuildDate = "unknown"
)

func main() {
	// Set version info in CLI package
	cli.SetVersion(Version, GitCommit, BuildDate)

	// Execute root command
	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
