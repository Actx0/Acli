// Copyright 2026 Actx0. All rights reserved.
// License can be found in the LICENSE file.

package cli

import (
	"context"
	"fmt"

	"github.com/Actx0/Gctx0"
	"github.com/spf13/cobra"
)

func NewMessageCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "message",
		Short: "Manage session messages",
	}
	cmd.AddCommand(NewMessageListCmd())
	cmd.AddCommand(NewMessageGetCmd())
	cmd.AddCommand(NewMessageCreateCmd())
	cmd.AddCommand(NewMessageSearchCmd())
	cmd.AddCommand(NewMessageDeleteCmd())
	return cmd
}

func requireAgentSession(agentID, sessionID string) error {
	if agentID == "" {
		return fmt.Errorf("--agent-id is required")
	}
	if sessionID == "" {
		return fmt.Errorf("--session-id is required")
	}
	return nil
}

func NewMessageListCmd() *cobra.Command {
	var agentID, sessionID string
	var limit, offset int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List messages",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAgentSession(agentID, sessionID); err != nil {
				return err
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			listed, err := client.Message.List(context.Background(), agentID, sessionID, limit, offset)
			if err != nil {
				return err
			}
			if jsonOutput {
				return printJSON(listed)
			}
			fmt.Printf("total=%d limit=%d offset=%d\n", listed.Total, listed.Limit, listed.Offset)
			for _, m := range listed.Messages {
				fmt.Printf("%s\t%s\t%s\n", m.ID, m.Role, m.Content)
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

func NewMessageGetCmd() *cobra.Command {
	var agentID, sessionID string
	cmd := &cobra.Command{
		Use:   "get <message-id>",
		Short: "Get a message",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAgentSession(agentID, sessionID); err != nil {
				return err
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			msg, err := client.Message.Get(context.Background(), agentID, sessionID, args[0])
			if err != nil {
				return err
			}
			if jsonOutput {
				return printJSON(msg)
			}
			fmt.Printf("id=%s role=%s\n%s\n", msg.ID, msg.Role, msg.Content)
			return nil
		},
	}
	cmd.Flags().StringVar(&agentID, "agent-id", "", "agent id")
	cmd.Flags().StringVar(&sessionID, "session-id", "", "session id")
	return cmd
}

func NewMessageCreateCmd() *cobra.Command {
	var agentID, sessionID, role string
	cmd := &cobra.Command{
		Use:   "create <content>",
		Short: "Create a message",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAgentSession(agentID, sessionID); err != nil {
				return err
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			msg, err := client.Message.Create(context.Background(), agentID, sessionID, gctx0.MessageInput{
				Role:    gctx0.MessageRole(role),
				Content: args[0],
			})
			if err != nil {
				return err
			}
			if jsonOutput {
				return printJSON(msg)
			}
			fmt.Printf("created id=%s role=%s\n", msg.ID, msg.Role)
			return nil
		},
	}
	cmd.Flags().StringVar(&agentID, "agent-id", "", "agent id")
	cmd.Flags().StringVar(&sessionID, "session-id", "", "session id")
	cmd.Flags().StringVar(&role, "role", string(gctx0.MessageRoleUser), "message role (system|user|assistant)")
	return cmd
}

func NewMessageSearchCmd() *cobra.Command {
	var agentID, sessionID string
	var limit int
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search messages",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAgentSession(agentID, sessionID); err != nil {
				return err
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			results, err := client.Message.Search(context.Background(), agentID, sessionID, args[0], limit)
			if err != nil {
				return err
			}
			if jsonOutput {
				return printJSON(results)
			}
			for _, hit := range results.Results {
				fmt.Printf("%.4f\t%s\t%s\t%s\n", hit.Score, hit.ID, hit.Role, hit.Text)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&agentID, "agent-id", "", "agent id")
	cmd.Flags().StringVar(&sessionID, "session-id", "", "session id")
	cmd.Flags().IntVar(&limit, "limit", 10, "max results")
	return cmd
}

func NewMessageDeleteCmd() *cobra.Command {
	var agentID, sessionID string
	cmd := &cobra.Command{
		Use:   "delete <message-id>",
		Short: "Delete a message",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireAgentSession(agentID, sessionID); err != nil {
				return err
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			if err := client.Message.Delete(context.Background(), agentID, sessionID, args[0]); err != nil {
				return err
			}
			return printOK("deleted " + args[0])
		},
	}
	cmd.Flags().StringVar(&agentID, "agent-id", "", "agent id")
	cmd.Flags().StringVar(&sessionID, "session-id", "", "session id")
	return cmd
}
