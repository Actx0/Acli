// Copyright 2026 Actx0. All rights reserved.
// License can be found in the LICENSE file.

package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
	BuildBy = "manual"
)

func NewVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print acli version",
		RunE: func(cmd *cobra.Command, args []string) error {
			info := map[string]string{
				"version": Version,
				"commit":  Commit,
				"date":    Date,
				"buildBy": BuildBy,
			}
			if jsonOutput {
				return printJSON(info)
			}
			fmt.Printf("acli %s (commit=%s date=%s buildBy=%s)\n", Version, Commit, Date, BuildBy)
			return nil
		},
	}
}
