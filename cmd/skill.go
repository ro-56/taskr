package cmd

import (
	"fmt"
	"os"
	"strconv"

	"github.com/ro-56/taskr/internal/skill"
	"github.com/spf13/cobra"
)

var skillInstallAgents bool

var skillCmd = &cobra.Command{
	Use:   "skill",
	Short: "Manage the taskr skill for coding agents",
}

var skillInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install or update the agent skill in the current directory",
	Long: `Writes the skill built into this binary to .claude/skills/taskr/SKILL.md.
Run it again to update; any local edits to the file are overwritten.
An existing copy in .agents/skills is updated too.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		cwd, err := os.Getwd()
		if err != nil {
			return err
		}

		paths, err := skill.Install(cwd, skillInstallAgents)
		if err != nil {
			return err
		}

		for _, p := range paths {
			fmt.Printf("installed skill version %d: %s\n", skill.Version, p)
		}
		return nil
	},
}

var skillCheckCmd = &cobra.Command{
	Use:   "check <skill-version>",
	Short: "Check that a skill version matches this taskr",
	Long: `Exits non-zero if the given skill version is not the one built into this binary.
Agents run this before using taskr, with the version stated in the skill they loaded.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		installed, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid skill version: %s\n", args[0])
			os.Exit(1)
		}

		if err := skill.Check(installed); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		fmt.Printf("skill version %d matches this taskr\n", installed)
		return nil
	},
}

func init() {
	skillInstallCmd.Flags().BoolVar(&skillInstallAgents, "agents", false, "also write to .agents/skills, for agents that don't read .claude/skills")
	skillCmd.AddCommand(skillInstallCmd, skillCheckCmd)
	rootCmd.AddCommand(skillCmd)
}
