// Copyright 2026 Actx0. All rights reserved.
// License can be found in the LICENSE file.

package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	jsonOutput  bool
	accessKey   string
	workspaceID string
	baseURL     string

	versionValue = "dev"
	commitValue  = "none"
	dateValue    = "unknown"
	builtByValue = "manual"
)

// SetVersionInfo sets build metadata injected via ldflags.
func SetVersionInfo(version, commit, date, builtBy string) {
	versionValue = version
	commitValue = commit
	dateValue = date
	builtByValue = builtBy
}

var rootCmd = &cobra.Command{
	Use:           "acli",
	Short:         "Actx0 command-line tool",
	Long:          "acli is the official CLI for the Actx0 platform (https://actx0.com).",
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute runs the root command.
func Execute() error {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return err
	}
	return nil
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "output structured JSON")
	rootCmd.PersistentFlags().StringVar(&accessKey, "access-key", "", "override ACTX0_ACCESS_KEY")
	rootCmd.PersistentFlags().StringVar(&workspaceID, "workspace-id", "", "override ACTX0_WORKSPACE_ID")
	rootCmd.PersistentFlags().StringVar(&baseURL, "base-url", "", "override ACTX0_BASE_URL")

	rootCmd.AddCommand(NewVersionCmd())
	rootCmd.AddCommand(NewStatusCmd())
	rootCmd.AddCommand(NewMeCmd())
	rootCmd.AddCommand(NewKnowledgeCmd())
	rootCmd.AddCommand(NewAgentCmd())
	rootCmd.AddCommand(NewPromptCmd())
	rootCmd.AddCommand(NewSessionCmd())
	rootCmd.AddCommand(NewMessageCmd())
	rootCmd.AddCommand(NewMemoryCmd())
}

func NewVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print acli version",
		RunE: func(cmd *cobra.Command, args []string) error {
			info := map[string]string{
				"version": versionValue,
				"commit":  commitValue,
				"date":    dateValue,
				"builtBy": builtByValue,
			}
			if jsonOutput {
				return printJSON(info)
			}
			fmt.Printf("acli %s (commit=%s date=%s builtBy=%s)\n", versionValue, commitValue, dateValue, builtByValue)
			return nil
		},
	}
}
