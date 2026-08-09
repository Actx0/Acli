// Copyright 2026 Actx0. All rights reserved.
// License can be found in the LICENSE file.

package cli

import (
	"context"
	"fmt"

	"github.com/Actx0/Gctx0"
	"github.com/spf13/cobra"
)

func NewSessionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "session",
		Short: "Manage agent sessions",
	}
	cmd.AddCommand(NewSessionListCmd())
	cmd.AddCommand(NewSessionGetCmd())
	cmd.AddCommand(NewSessionCreateCmd())
	cmd.AddCommand(NewSessionUpdateCmd())
	cmd.AddCommand(NewSessionDeleteCmd())
	return cmd
}

func sessionLookup(externalID string, labels []string) (gctx0.SessionLookup, error) {
	parsed, err := ParseLabels(labels)
	if err != nil {
		return gctx0.SessionLookup{}, err
	}
	return gctx0.SessionLookup{ExternalID: externalID, Labels: parsed}, nil
}

func NewSessionListCmd() *cobra.Command {
	var agentID, externalID string
	var labels []string
	var limit, offset int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List sessions for an agent",
		RunE: func(cmd *cobra.Command, args []string) error {
			if agentID == "" {
				return fmt.Errorf("--agent-id is required")
			}
			lookup, err := sessionLookup(externalID, labels)
			if err != nil {
				return err
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			listed, err := client.Session.List(context.Background(), agentID, lookup, limit, offset)
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(listed)
			}
			fmt.Printf("total=%d limit=%d offset=%d\n", listed.Total, listed.Limit, listed.Offset)
			for _, s := range listed.Sessions {
				fmt.Printf("%s\t%s\t%s\n", s.ID, s.Status, s.Title)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&agentID, "agent-id", "", "agent id")
	cmd.Flags().StringVar(&externalID, "external-id", "", "filter by external id")
	cmd.Flags().StringArrayVar(&labels, "label", nil, "filter label as key=value (repeatable)")
	cmd.Flags().IntVar(&limit, "limit", 50, "page size")
	cmd.Flags().IntVar(&offset, "offset", 0, "page offset")
	return cmd
}

func NewSessionGetCmd() *cobra.Command {
	var agentID, sessionID, externalID string
	var labels []string
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Get a session by id or labels",
		RunE: func(cmd *cobra.Command, args []string) error {
			if agentID == "" {
				return fmt.Errorf("--agent-id is required")
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			var session *gctx0.Session
			if sessionID != "" {
				session, err = client.Session.Get(context.Background(), agentID, sessionID)
			} else {
				lookup, lerr := sessionLookup(externalID, labels)
				if lerr != nil {
					return lerr
				}
				session, err = client.Session.GetByLabels(context.Background(), agentID, lookup)
			}
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(session)
			}
			fmt.Printf("id=%s status=%s title=%s external_id=%s\n", session.ID, session.Status, session.Title, session.ExternalID)
			return nil
		},
	}
	cmd.Flags().StringVar(&agentID, "agent-id", "", "agent id")
	cmd.Flags().StringVar(&sessionID, "session-id", "", "session id")
	cmd.Flags().StringVar(&externalID, "external-id", "", "external id")
	cmd.Flags().StringArrayVar(&labels, "label", nil, "label as key=value (repeatable)")
	return cmd
}

func NewSessionCreateCmd() *cobra.Command {
	var agentID, externalID, title string
	var labels []string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a session",
		RunE: func(cmd *cobra.Command, args []string) error {
			if agentID == "" {
				return fmt.Errorf("--agent-id is required")
			}
			lookup, err := sessionLookup(externalID, labels)
			if err != nil {
				return err
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			session, err := client.Session.Create(context.Background(), agentID, lookup, title)
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(session)
			}
			fmt.Printf("created id=%s title=%s\n", session.ID, session.Title)
			return nil
		},
	}
	cmd.Flags().StringVar(&agentID, "agent-id", "", "agent id")
	cmd.Flags().StringVar(&externalID, "external-id", "", "external id")
	cmd.Flags().StringArrayVar(&labels, "label", nil, "label as key=value (repeatable)")
	cmd.Flags().StringVar(&title, "title", "", "session title")
	return cmd
}

func NewSessionUpdateCmd() *cobra.Command {
	var agentID, externalID, title string
	var labels, setLabels []string
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update a session matched by external id or labels",
		RunE: func(cmd *cobra.Command, args []string) error {
			if agentID == "" {
				return fmt.Errorf("--agent-id is required")
			}
			lookup, err := sessionLookup(externalID, labels)
			if err != nil {
				return err
			}
			newLabels, err := ParseLabels(setLabels)
			if err != nil {
				return err
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			session, err := client.Session.Update(context.Background(), agentID, lookup, title, newLabels)
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(session)
			}
			fmt.Printf("updated id=%s title=%s\n", session.ID, session.Title)
			return nil
		},
	}
	cmd.Flags().StringVar(&agentID, "agent-id", "", "agent id")
	cmd.Flags().StringVar(&externalID, "external-id", "", "external id")
	cmd.Flags().StringArrayVar(&labels, "label", nil, "lookup label as key=value (repeatable)")
	cmd.Flags().StringArrayVar(&setLabels, "set-label", nil, "new label as key=value (repeatable)")
	cmd.Flags().StringVar(&title, "title", "", "session title")
	return cmd
}

func NewSessionDeleteCmd() *cobra.Command {
	var agentID, externalID string
	var labels []string
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a session matched by external id or labels",
		RunE: func(cmd *cobra.Command, args []string) error {
			if agentID == "" {
				return fmt.Errorf("--agent-id is required")
			}
			lookup, err := sessionLookup(externalID, labels)
			if err != nil {
				return err
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			if err := client.Session.Delete(context.Background(), agentID, lookup); err != nil {
				return err
			}
			return PrintOK("deleted session")
		},
	}
	cmd.Flags().StringVar(&agentID, "agent-id", "", "agent id")
	cmd.Flags().StringVar(&externalID, "external-id", "", "external id")
	cmd.Flags().StringArrayVar(&labels, "label", nil, "label as key=value (repeatable)")
	return cmd
}
