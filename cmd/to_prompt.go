package main

import (
	"fmt"
	"os"
	"path/filepath"

	skillrefgo "github.com/dingdinglz/skill-ref-go"
	"github.com/spf13/cobra"
)

var toPromptCmd = &cobra.Command{
	Use:   "to-prompt [skill_paths...]",
	Short: "Generate <available_skills> XML for agent prompts",
	Long: `Generate <available_skills> XML for agent prompts.

Accepts one or more skill directories.

Exit codes:
    0: Success
    1: Error`,
	Args: cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		resolvedPaths := make([]string, 0, len(args))
		for _, skillPath := range args {
			absPath, err := filepath.Abs(skillPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error resolving path: %s\n", err)
				os.Exit(1)
			}
			if isSkillMdFile(absPath) {
				resolvedPaths = append(resolvedPaths, filepath.Dir(absPath))
			} else {
				resolvedPaths = append(resolvedPaths, absPath)
			}
		}

		output, err := skillrefgo.ToPrompt(resolvedPaths)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %s\n", err)
			os.Exit(1)
		}
		fmt.Println(output)
	},
}

func init() {
	rootCmd.AddCommand(toPromptCmd)
}
