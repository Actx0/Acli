// Copyright 2026 Actx0. All rights reserved.
// License can be found in the LICENSE file.

package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

func NewStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Check API health and credential presence",
		RunE: func(cmd *cobra.Command, args []string) error {
			keySet := ResolveAccessKey() != ""
			wsSet := ResolveWorkspaceID() != ""
			base := ResolveBaseURL()
			if base == "" {
				base = "https://app.actx0.com"
			}

			out := map[string]any{
				"access_key_set":   keySet,
				"workspace_id_set": wsSet,
				"base_url":         base,
			}

			if !keySet {
				out["ok"] = false
				out["error"] = envAccessKey + " is not set"
				if jsonOutput {
					return PrintJSON(out)
				}
				return fmt.Errorf("%s is not set", envAccessKey)
			}

			client, err := NewClient(false)
			if err != nil {
				return err
			}
			defer client.Close()

			health, err := client.Health(context.Background())
			if err != nil {
				out["ok"] = false
				out["error"] = err.Error()
				if jsonOutput {
					_ = PrintJSON(out)
					return err
				}
				return err
			}

			out["ok"] = true
			out["health"] = health
			if jsonOutput {
				return PrintJSON(out)
			}
			fmt.Printf("ok base_url=%s access_key=set workspace_id=%s\n", base, map[bool]string{true: "set", false: "unset"}[wsSet])
			fmt.Printf("health=%v\n", health)
			return nil
		},
	}
}

func NewMeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "me",
		Short: "Show the current access-key principal",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := NewClient(false)
			if err != nil {
				return err
			}
			defer client.Close()

			me, err := client.Me.Get(context.Background())
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(me)
			}
			fmt.Printf("principal_type=%s\n", me.PrincipalType)
			fmt.Printf("access_key_id=%s name=%s workspace_id=%s\n", me.AccessKey.ID, me.AccessKey.Name, me.AccessKey.WorkspaceID)
			if len(me.AccessKey.Permissions) > 0 {
				fmt.Printf("permissions=%v\n", me.AccessKey.Permissions)
			}
			return nil
		},
	}
}
