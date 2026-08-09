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
	cli.SetVersionInfo(version, commit, date, builtBy)
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
