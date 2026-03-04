package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	skillrefgo "github.com/dingdinglz/skill-ref-go"
	"github.com/spf13/cobra"
)

// isSkillMdFile checks if the given path is a SKILL.md file.
func isSkillMdFile(path string) bool {
	base := filepath.Base(path)
	if strings.EqualFold(base, "skill.md") && skillrefgo.FileExists(path) {
		return true
	}
	return false
}

var validateCmd = &cobra.Command{
	Use:   "validate [skill_path]",
	Short: "Validate a skill directory",
	Long: `Validate a skill directory.

Checks that the skill has a valid SKILL.md with proper frontmatter,
correct naming conventions, and required fields.

Exit codes:
    0: Valid skill
    1: Validation errors found`,
	Args: cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		skillPath := args[0]

		// Convert to absolute path
		absPath, err := filepath.Abs(skillPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error resolving path: %s\n", err)
			os.Exit(1)
		}
		skillPath = absPath

		// If the path is a SKILL.md file, use its parent directory
		if isSkillMdFile(skillPath) {
			skillPath = filepath.Dir(skillPath)
		}

		// Validate the skill directory
		err = skillrefgo.Validate(skillPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Validation failed for %s:\n", skillPath)
			for _, line := range strings.Split(err.Error(), "\n") {
				fmt.Fprintf(os.Stderr, "  - %s\n", line)
			}
			os.Exit(1)
		}

		fmt.Printf("Valid skill: %s\n", skillPath)
	},
}

func init() {
	rootCmd.AddCommand(validateCmd)
}
