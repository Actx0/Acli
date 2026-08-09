// Copyright 2026 Actx0. All rights reserved.
// License can be found in the LICENSE file.

package cli

import (
	"context"
	"fmt"

	"github.com/Actx0/Gctx0"
	"github.com/spf13/cobra"
)

func NewPromptCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "prompt",
		Short: "Manage workspace prompts",
	}
	cmd.AddCommand(NewPromptListCmd())
	cmd.AddCommand(NewPromptGetCmd())
	cmd.AddCommand(NewPromptCreateCmd())
	cmd.AddCommand(NewPromptDeleteCmd())
	cmd.AddCommand(NewPromptGetByNameCmd())
	cmd.AddCommand(NewPromptVersionsCmd())
	return cmd
}

func NewPromptListCmd() *cobra.Command {
	var limit, offset int
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List prompts",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			listed, err := client.Prompt.List(context.Background(), limit, offset)
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(listed)
			}
			fmt.Printf("total=%d limit=%d offset=%d\n", listed.Total, listed.Limit, listed.Offset)
			for _, p := range listed.Prompts {
				fmt.Printf("%s\t%s\tversions=%d\n", p.PromptID, p.Name, p.VersionCount)
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 50, "page size")
	cmd.Flags().IntVar(&offset, "offset", 0, "page offset")
	return cmd
}

func NewPromptGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <prompt-id>",
		Short: "Get prompt info by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			info, err := client.Prompt.Get(context.Background(), args[0])
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(info)
			}
			fmt.Printf("prompt_id=%s name=%s handle=%s versions=%d\n", info.PromptID, info.Name, info.Handle, info.VersionCount)
			return nil
		},
	}
}

func NewPromptCreateCmd() *cobra.Command {
	var typ, description, content string
	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "Create a prompt",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if content == "" {
				return fmt.Errorf("--content is required")
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			info, err := client.Prompt.Create(context.Background(), args[0], gctx0.PromptType(typ), content, gctx0.PromptWriteOptions{
				Description: description,
			})
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(info)
			}
			fmt.Printf("created prompt_id=%s name=%s\n", info.PromptID, info.Name)
			return nil
		},
	}
	cmd.Flags().StringVar(&typ, "type", string(gctx0.PromptTypeText), "prompt type (text|chat)")
	cmd.Flags().StringVar(&description, "description", "", "prompt description")
	cmd.Flags().StringVar(&content, "content", "", "prompt content")
	return cmd
}

func NewPromptDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <prompt-id>",
		Short: "Delete a prompt",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			if err := client.Prompt.Delete(context.Background(), args[0]); err != nil {
				return err
			}
			return PrintOK("deleted " + args[0])
		},
	}
}

func NewPromptGetByNameCmd() *cobra.Command {
	var version string
	cmd := &cobra.Command{
		Use:   "get-by-name <name>",
		Short: "Get a prompt version by name/handle",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			prompt, err := client.Prompt.GetByName(context.Background(), args[0], version)
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(prompt)
			}
			fmt.Printf("id=%s name=%s version=%d production=%v\n", prompt.ID, prompt.Name, prompt.Version, prompt.Production)
			fmt.Println(prompt.Content)
			return nil
		},
	}
	cmd.Flags().StringVar(&version, "version", "", "prompt version number")
	return cmd
}

func NewPromptVersionsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "versions",
		Short: "Manage prompt versions",
	}
	cmd.AddCommand(NewPromptVersionsListCmd())
	cmd.AddCommand(NewPromptVersionsGetCmd())
	cmd.AddCommand(NewPromptVersionsCreateCmd())
	cmd.AddCommand(NewPromptVersionsDeleteCmd())
	return cmd
}

func NewPromptVersionsListCmd() *cobra.Command {
	var limit, offset int
	cmd := &cobra.Command{
		Use:   "list <prompt-id>",
		Short: "List prompt versions",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			listed, err := client.Prompt.ListVersions(context.Background(), args[0], limit, offset)
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(listed)
			}
			fmt.Printf("total=%d limit=%d offset=%d\n", listed.Total, listed.Limit, listed.Offset)
			for _, v := range listed.Versions {
				fmt.Printf("%s\tv%d\tproduction=%v\t%s\n", v.ID, v.Version, v.Production, v.Status)
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 50, "page size")
	cmd.Flags().IntVar(&offset, "offset", 0, "page offset")
	return cmd
}

func NewPromptVersionsGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <prompt-id> <version-id>",
		Short: "Get a prompt version",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			prompt, err := client.Prompt.GetVersion(context.Background(), args[0], args[1])
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(prompt)
			}
			fmt.Printf("id=%s version=%d production=%v\n", prompt.ID, prompt.Version, prompt.Production)
			fmt.Println(prompt.Content)
			return nil
		},
	}
}

func NewPromptVersionsCreateCmd() *cobra.Command {
	var typ, content string
	cmd := &cobra.Command{
		Use:   "create <prompt-id>",
		Short: "Create a prompt version",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if content == "" {
				return fmt.Errorf("--content is required")
			}
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			prompt, err := client.Prompt.CreateVersion(context.Background(), args[0], gctx0.PromptType(typ), content, gctx0.PromptWriteOptions{})
			if err != nil {
				return err
			}
			if jsonOutput {
				return PrintJSON(prompt)
			}
			fmt.Printf("created id=%s version=%d\n", prompt.ID, prompt.Version)
			return nil
		},
	}
	cmd.Flags().StringVar(&typ, "type", string(gctx0.PromptTypeText), "prompt type (text|chat)")
	cmd.Flags().StringVar(&content, "content", "", "prompt content")
	return cmd
}

func NewPromptVersionsDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <prompt-id> <version-id>",
		Short: "Delete a prompt version",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := NewClient(true)
			if err != nil {
				return err
			}
			defer client.Close()

			if err := client.Prompt.DeleteVersion(context.Background(), args[0], args[1]); err != nil {
				return err
			}
			return PrintOK("deleted " + args[1])
		},
	}
}
