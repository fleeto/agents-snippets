package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/dusti/agent-rules-pack/internal/rulespack"
	"github.com/spf13/cobra"
)

func Execute() error {
	return newRootCmd(os.Stdout).Execute()
}

func newRootCmd(out io.Writer) *cobra.Command {
	root := &cobra.Command{
		Use:           "agent-rules-pack",
		Short:         "Manage reusable AGENTS.md snippets",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetOut(out)

	root.AddCommand(newInitCmd(out))
	root.AddCommand(newAddCmd(out))
	root.AddCommand(newRemoveCmd(out))
	root.AddCommand(newUpdateCmd(out))
	root.AddCommand(newListCmd(out))
	root.AddCommand(newShowCmd(out))
	root.AddCommand(newSearchCmd(out))
	return root
}

func newInitCmd(out io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "init [snippet...]",
		Short: "Create .agents.yml and AGENTS.md",
		Example: strings.TrimSpace(`
agent-rules-pack init git docker golang
agent-rules-pack init python
`),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				args = []string{"git"}
			}
			cfg, err := rulespack.Init(args)
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "Initialized %s and %s with snippets: %s\n", rulespack.ConfigFile, rulespack.AgentsFile, strings.Join(cfg.Snippets, ", "))
			return nil
		},
	}
}

func newAddCmd(out io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "add <snippet> [snippet...]",
		Short: "Add snippets to this project",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := rulespack.Add(args); err != nil {
				return err
			}
			fmt.Fprintf(out, "Added snippets: %s\n", strings.Join(args, ", "))
			return nil
		},
	}
}

func newRemoveCmd(out io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "remove <snippet> [snippet...]",
		Short: "Remove snippets from this project",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := rulespack.Remove(args); err != nil {
				return err
			}
			fmt.Fprintf(out, "Removed snippets: %s\n", strings.Join(args, ", "))
			return nil
		},
	}
}

func newUpdateCmd(out io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "update",
		Short: "Regenerate the managed block in AGENTS.md",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := rulespack.Update(); err != nil {
				return err
			}
			fmt.Fprintf(out, "Updated %s\n", rulespack.AgentsFile)
			return nil
		},
	}
}

func newListCmd(out io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List available snippets",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, snippet := range rulespack.ListSnippets() {
				fmt.Fprintf(out, "%-10s %s\n", snippet.Name, snippet.Description)
			}
			return nil
		},
	}
}

func newShowCmd(out io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "show <snippet>",
		Short: "Show snippet metadata and content",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			snippet, err := rulespack.GetSnippet(args[0])
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "name: %s\nversion: %s\ntags: %s\n", snippet.Name, snippet.Version, strings.Join(snippet.Tags, ", "))
			if len(snippet.Dependencies) > 0 {
				fmt.Fprintf(out, "dependencies: %s\n", strings.Join(snippet.Dependencies, ", "))
			}
			fmt.Fprintf(out, "description: %s\n\n%s", snippet.Description, snippet.Body)
			return nil
		},
	}
}

func newSearchCmd(out io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "search <query>",
		Short: "Search available snippets",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, snippet := range rulespack.SearchSnippets(args[0]) {
				fmt.Fprintf(out, "%-10s %s\n", snippet.Name, snippet.Description)
			}
			return nil
		},
	}
}
