// Copyright 2026 Actx0. All rights reserved.
// License can be found in the LICENSE file.

package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

func NewKnowledgeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "knowledge",
		Aliases: []string{"docs", "document"},
		Short:   "Manage workspace knowledge documents",
	}

	cmd.AddCommand(NewKnowledgeListCmd())
	cmd.AddCommand(NewKnowledgeUploadCmd())
	cmd.AddCommand(NewKnowledgeSearchCmd())
	cmd.AddCommand(NewKnowledgeDeleteCmd())
	cmd.AddCommand(NewKnowledgeExistsCmd())
	return cmd
}

func NewKnowledgeListCmd() *cobra.Command {
	var limit, offset int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List documents",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			listed, err := client.Knowledge.List(context.Background(), limit, offset)
			if err != nil {
				return err
			}
			if jsonOutput {
				return printJSON(listed)
			}
			fmt.Printf("total=%d limit=%d offset=%d\n", listed.Total, listed.Limit, listed.Offset)
			for _, doc := range listed.Documents {
				fmt.Printf("%s\t%s\t%s\t%s\n", doc.ID, doc.Status, doc.Filename, doc.Title)
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 50, "page size")
	cmd.Flags().IntVar(&offset, "offset", 0, "page offset")
	return cmd
}

func NewKnowledgeUploadCmd() *cobra.Command {
	var title string
	var labels []string
	cmd := &cobra.Command{
		Use:   "upload <file>",
		Short: "Upload a document",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			parsed, err := parseLabels(labels)
			if err != nil {
				return err
			}
			client, err := newClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			doc, err := client.Knowledge.Upload(context.Background(), args[0], title, parsed)
			if err != nil {
				return err
			}
			if jsonOutput {
				return printJSON(doc)
			}
			fmt.Printf("uploaded id=%s status=%s filename=%s\n", doc.ID, doc.Status, doc.Filename)
			return nil
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "document title")
	cmd.Flags().StringArrayVar(&labels, "label", nil, "label as key=value (repeatable)")
	return cmd
}

func NewKnowledgeSearchCmd() *cobra.Command {
	var limit int
	var labels []string
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search documents",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			parsed, err := parseLabels(labels)
			if err != nil {
				return err
			}
			client, err := newClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			results, err := client.Knowledge.Search(context.Background(), args[0], parsed, limit)
			if err != nil {
				return err
			}
			if jsonOutput {
				return printJSON(results)
			}
			for _, hit := range results.Results {
				fmt.Printf("%.4f\t%s\t%s\n", hit.Score, hit.DocumentID, hit.Text)
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 10, "max results")
	cmd.Flags().StringArrayVar(&labels, "label", nil, "label as key=value (repeatable)")
	return cmd
}

func NewKnowledgeDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <document-id>",
		Short: "Delete a document",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			if err := client.Knowledge.Delete(context.Background(), args[0]); err != nil {
				return err
			}
			return printOK("deleted " + args[0])
		},
	}
}

func NewKnowledgeExistsCmd() *cobra.Command {
	var labels []string
	var pageSize int
	cmd := &cobra.Command{
		Use:   "exists <file>",
		Short: "Check whether an equivalent document already exists",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			parsed, err := parseLabels(labels)
			if err != nil {
				return err
			}
			client, err := newClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			doc, err := client.Knowledge.Exists(context.Background(), args[0], parsed, pageSize)
			if err != nil {
				return err
			}
			if jsonOutput {
				if doc == nil {
					return printJSON(map[string]any{"exists": false})
				}
				return printJSON(map[string]any{"exists": true, "document": doc})
			}
			if doc == nil {
				fmt.Println("exists=false")
				return nil
			}
			fmt.Printf("exists=true id=%s status=%s\n", doc.ID, doc.Status)
			return nil
		},
	}
	cmd.Flags().StringArrayVar(&labels, "label", nil, "label as key=value (repeatable)")
	cmd.Flags().IntVar(&pageSize, "page-size", 50, "list page size while scanning")
	return cmd
}
