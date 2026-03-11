package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	skillrefgo "github.com/dingdinglz/skill-ref-go"
	"github.com/spf13/cobra"
)

var readPropertiesCmd = &cobra.Command{
	Use:   "read-properties [skill_path]",
	Short: "Read and print skill properties as JSON",
	Long: `Read and print skill properties as JSON.

Parses the YAML frontmatter from SKILL.md and outputs the
properties as JSON.

Exit codes:
    0: Success
    1: Parse error`,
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

		// Read properties from SKILL.md
		props, err := skillrefgo.ReadProperties(skillPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %s\n", err)
			os.Exit(1)
		}

		// Output as formatted JSON
		jsonBytes, err := json.MarshalIndent(props, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %s\n", err)
			os.Exit(1)
		}
		fmt.Println(string(jsonBytes))
	},
}

func init() {
	rootCmd.AddCommand(readPropertiesCmd)
}
