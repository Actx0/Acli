// Copyright 2026 Actx0. All rights reserved.
// License can be found in the LICENSE file.

package cli

import (
	"context"
	"fmt"

	"github.com/Actx0/Gctx0"
	"github.com/spf13/cobra"
)

func NewMemoryCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "memory",
		Short: "Manage session memories",
	}
	cmd.AddCommand(NewMemoryListCmd())
	cmd.AddCommand(NewMemoryGetCmd())
	cmd.AddCommand(NewMemoryAddCmd())
	cmd.AddCommand(NewMemorySearchCmd())
	cmd.AddCommand(NewMemoryUpdateCmd())
	cmd.AddCommand(NewMemoryDeleteCmd())
	return cmd
}

func NewMemoryListCmd() *cobra.Command {
	var agentID, sessionID string
	var limit, offset int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List memories",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := RequireAgentSession(agentID, sessionID); err != nil {
				return err
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			listed, err := client.Memory.List(context.Background(), agentID, sessionID, limit, offset)
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(listed)
			}
			fmt.Printf("total=%d limit=%d offset=%d\n", listed.Total, listed.Limit, listed.Offset)
			for _, m := range listed.Memories {
				fmt.Printf("%s\t%s\t%s\n", m.ID, m.Kind, m.Content)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&agentID, "agent-id", "", "agent id")
	cmd.Flags().StringVar(&sessionID, "session-id", "", "session id")
	cmd.Flags().IntVar(&limit, "limit", 50, "page size")
	cmd.Flags().IntVar(&offset, "offset", 0, "page offset")
	return cmd
}

func NewMemoryGetCmd() *cobra.Command {
	var agentID, sessionID string
	cmd := &cobra.Command{
		Use:   "get <memory-id>",
		Short: "Get a memory",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := RequireAgentSession(agentID, sessionID); err != nil {
				return err
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			memory, err := client.Memory.Get(context.Background(), agentID, sessionID, args[0])
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(memory)
			}
			fmt.Printf("id=%s kind=%s\n%s\n", memory.ID, memory.Kind, memory.Content)
			return nil
		},
	}
	cmd.Flags().StringVar(&agentID, "agent-id", "", "agent id")
	cmd.Flags().StringVar(&sessionID, "session-id", "", "session id")
	return cmd
}

func NewMemoryAddCmd() *cobra.Command {
	var agentID, sessionID, kind string
	cmd := &cobra.Command{
		Use:   "add <content>",
		Short: "Add a memory",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := RequireAgentSession(agentID, sessionID); err != nil {
				return err
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			memory, err := client.Memory.Create(context.Background(), agentID, sessionID, gctx0.MemoryInput{
				Kind:    gctx0.MemoryKind(kind),
				Content: args[0],
			})
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(memory)
			}
			fmt.Printf("created id=%s kind=%s\n", memory.ID, memory.Kind)
			return nil
		},
	}
	cmd.Flags().StringVar(&agentID, "agent-id", "", "agent id")
	cmd.Flags().StringVar(&sessionID, "session-id", "", "session id")
	cmd.Flags().StringVar(&kind, "kind", string(gctx0.MemoryKindFact), "memory kind (summary|fact|preference)")
	return cmd
}

func NewMemorySearchCmd() *cobra.Command {
	var agentID, sessionID string
	var limit int
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search memories",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := RequireAgentSession(agentID, sessionID); err != nil {
				return err
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			results, err := client.Memory.Search(context.Background(), agentID, sessionID, args[0], limit)
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(results)
			}
			for _, hit := range results.Results {
				fmt.Printf("%.4f\t%s\t%s\t%s\n", hit.Score, hit.ID, hit.Kind, hit.Text)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&agentID, "agent-id", "", "agent id")
	cmd.Flags().StringVar(&sessionID, "session-id", "", "session id")
	cmd.Flags().IntVar(&limit, "limit", 10, "max results")
	return cmd
}

func NewMemoryUpdateCmd() *cobra.Command {
	var agentID, sessionID, kind string
	cmd := &cobra.Command{
		Use:   "update <memory-id> <content>",
		Short: "Update a memory",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := RequireAgentSession(agentID, sessionID); err != nil {
				return err
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			memory, err := client.Memory.Update(context.Background(), agentID, sessionID, args[0], args[1], gctx0.MemoryKind(kind), nil)
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(memory)
			}
			fmt.Printf("updated id=%s kind=%s\n", memory.ID, memory.Kind)
			return nil
		},
	}
	cmd.Flags().StringVar(&agentID, "agent-id", "", "agent id")
	cmd.Flags().StringVar(&sessionID, "session-id", "", "session id")
	cmd.Flags().StringVar(&kind, "kind", "", "memory kind (summary|fact|preference)")
	return cmd
}

func NewMemoryDeleteCmd() *cobra.Command {
	var agentID, sessionID string
	cmd := &cobra.Command{
		Use:   "delete <memory-id>",
		Short: "Delete a memory",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := RequireAgentSession(agentID, sessionID); err != nil {
				return err
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			if err := client.Memory.Delete(context.Background(), agentID, sessionID, args[0]); err != nil {
				return err
			}
			return PrintOK("deleted " + args[0])
		},
	}
	cmd.Flags().StringVar(&agentID, "agent-id", "", "agent id")
	cmd.Flags().StringVar(&sessionID, "session-id", "", "session id")
	return cmd
}
