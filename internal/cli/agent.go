// Copyright 2026 Actx0. All rights reserved.
// License can be found in the LICENSE file.

package cli

import (
	"context"
	"fmt"

	"github.com/Actx0/Gctx0"
	"github.com/spf13/cobra"
)

func NewAgentCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "agent",
		Short: "Manage workspace agents",
	}
	cmd.AddCommand(NewAgentListCmd())
	cmd.AddCommand(NewAgentGetCmd())
	cmd.AddCommand(NewAgentCreateCmd())
	cmd.AddCommand(NewAgentUpdateCmd())
	cmd.AddCommand(NewAgentDeleteCmd())
	return cmd
}

func NewAgentListCmd() *cobra.Command {
	var limit, offset int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List agents",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			listed, err := client.Agent.List(context.Background(), limit, offset)
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(listed)
			}
			fmt.Printf("total=%d limit=%d offset=%d\n", listed.Total, listed.Limit, listed.Offset)
			for _, agent := range listed.Agents {
				fmt.Printf("%s\t%s\t%s\n", agent.ID, agent.Status, agent.Name)
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 50, "page size")
	cmd.Flags().IntVar(&offset, "offset", 0, "page offset")
	return cmd
}

func NewAgentGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <agent-id>",
		Short: "Get an agent",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			agent, err := client.Agent.Get(context.Background(), args[0])
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(agent)
			}
			fmt.Printf("id=%s name=%s status=%s handle=%s\n", agent.ID, agent.Name, agent.Status, agent.Handle)
			if agent.Description != "" {
				fmt.Printf("description=%s\n", agent.Description)
			}
			return nil
		},
	}
}

func NewAgentCreateCmd() *cobra.Command {
	var description string
	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "Create an agent",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			agent, err := client.Agent.Create(context.Background(), args[0], description, gctx0.AgentWriteOptions{})
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(agent)
			}
			fmt.Printf("created id=%s name=%s\n", agent.ID, agent.Name)
			return nil
		},
	}
	cmd.Flags().StringVar(&description, "description", "", "agent description")
	return cmd
}

func NewAgentUpdateCmd() *cobra.Command {
	var name, description string
	cmd := &cobra.Command{
		Use:   "update <agent-id>",
		Short: "Update an agent",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			agent, err := client.Agent.Update(context.Background(), args[0], name, description, gctx0.AgentWriteOptions{})
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(agent)
			}
			fmt.Printf("updated id=%s name=%s\n", agent.ID, agent.Name)
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "agent name")
	cmd.Flags().StringVar(&description, "description", "", "agent description")
	return cmd
}

func NewAgentDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <agent-id>",
		Short: "Delete an agent",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			if err := client.Agent.Delete(context.Background(), args[0]); err != nil {
				return err
			}
			return PrintOK("deleted " + args[0])
		},
	}
}
