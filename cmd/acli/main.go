// Copyright 2026 Actx0. All rights reserved.
// License can be found in the LICENSE file.

package main

import (
	"os"

	"github.com/Actx0/Acli/internal/cli"
)

// Set by GoReleaser ldflags.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
	builtBy = "manual"
)

func main() {
	cli.Version = version
	cli.Commit = commit
	cli.Date = date
	cli.BuildBy = builtBy

	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
