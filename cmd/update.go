package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/ro-56/taskr/internal/tickets"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update ticket fields non-interactively",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}

		flags := cmd.Flags()
		opts := tickets.UpdateOptions{}

		if flags.Changed("title") {
			v, _ := flags.GetString("title")
			opts.Title = &v
		}
		if flags.Changed("priority") {
			v, _ := flags.GetInt("priority")
			opts.Priority = &v
		}
		if flags.Changed("mode") {
			v, _ := flags.GetString("mode")
			opts.Mode = &v
		}
		if flags.Changed("tags") {
			raw, _ := flags.GetString("tags")
			opts.Tags = strings.Split(raw, ",")
		}
		if flags.Changed("body") && flags.Changed("append") {
			fmt.Fprintln(os.Stderr, "--body and --append cannot be used together: --body replaces the body, --append adds to it")
			os.Exit(1)
		}
		if flags.Changed("body") {
			raw, _ := flags.GetString("body")
			v, err := textOrStdin(raw, cmd.InOrStdin())
			if err != nil {
				fmt.Fprintf(os.Stderr, "--body: %v\n", err)
				os.Exit(1)
			}
			opts.Body = &v
		}
		if flags.Changed("append") {
			raw, _ := flags.GetStringArray("append")
			if len(raw) > 1 {
				fmt.Fprintln(os.Stderr, "--append can be used only once per command")
				os.Exit(1)
			}
			v, err := textOrStdin(raw[0], cmd.InOrStdin())
			if err != nil {
				fmt.Fprintf(os.Stderr, "--append: %v\n", err)
				os.Exit(1)
			}
			opts.Append = &v
		}

		err = tickets.Update(cwd, args[0], opts)
		if err != nil {
			var ambErr *tickets.ErrAmbiguous
			if errors.As(err, &ambErr) {
				fmt.Fprintln(os.Stderr, "ambiguous ID — did you mean one of:")
				for _, m := range ambErr.Matches {
					fmt.Fprintf(os.Stderr, "  %s\n", m)
				}
				os.Exit(1)
			}
			if errors.Is(err, tickets.ErrNotFound) {
				fmt.Fprintf(os.Stderr, "ticket not found: %s\n", args[0])
				os.Exit(1)
			}
			if errors.Is(err, tickets.ErrInvalidPriority) {
				fmt.Fprintln(os.Stderr, "invalid priority: must be 0–3")
				os.Exit(1)
			}
			if errors.Is(err, tickets.ErrInvalidMode) {
				fmt.Fprintln(os.Stderr, "invalid mode: must be afk or hitl")
				os.Exit(1)
			}
			if errors.Is(err, tickets.ErrEmptyAppend) {
				fmt.Fprintln(os.Stderr, "--append: text is empty")
				os.Exit(1)
			}
			return err
		}

		fmt.Printf("updated %s\n", args[0])
		return nil
	},
}

func init() {
	updateCmd.Flags().String("title", "", "New title")
	updateCmd.Flags().Int("priority", 0, "New priority (0–3)")
	updateCmd.Flags().String("mode", "", "New mode (afk or hitl)")
	updateCmd.Flags().String("tags", "", "Comma-separated tags (replaces existing)")
	updateCmd.Flags().String("body", "", "New body content (replaces existing; empty string clears body; - reads stdin)")
	// An array only so that a repeated flag can be refused; a plain string flag
	// would silently keep the last value.
	updateCmd.Flags().StringArray("append", nil, "Text to add at the end of the body, after a blank line (- reads stdin)")
	rootCmd.AddCommand(updateCmd)
}
