package skillrefgo

import (
	"fmt"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// findSkillMd finds the SKILL.md file in a skill directory.
// Prefers SKILL.md (uppercase) but accepts skill.md (lowercase).
// Returns the path to the SKILL.md file, or empty string if not found.
func findSkillMd(skillDir string) string {
	for _, name := range []string{"SKILL.md", "skill.md"} {
		path := filepath.Join(skillDir, name)
		if FileExists(path) {
			return path
		}
	}
	return ""
}

// parseFrontmatter parses YAML frontmatter from SKILL.md content.
// Returns the metadata dict, markdown body, and an error if parsing fails.
func parseFrontmatter(content string) (map[string]interface{}, string, error) {
	if !strings.HasPrefix(content, "---") {
		return nil, "", ErrFrontmatterMissing
	}

	parts := strings.SplitN(content, "---", 3)
	if len(parts) < 3 {
		return nil, "", ErrFrontmatterNotClosed
	}

	frontmatterStr := parts[1]
	body := strings.TrimSpace(parts[2])

	var metadata map[string]interface{}
	if err := yaml.Unmarshal([]byte(frontmatterStr), &metadata); err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrInvalidYAML, err)
	}

	if metadata == nil {
		return nil, "", ErrFrontmatterNotMap
	}

	// Convert metadata["metadata"] values to string if it's a map
	if inner, ok := metadata["metadata"]; ok {
		if innerMap, ok := inner.(map[string]interface{}); ok {
			strMap := make(map[string]interface{})
			for k, v := range innerMap {
				strMap[k] = fmt.Sprintf("%v", v)
			}
			metadata["metadata"] = strMap
		}
	}

	return metadata, body, nil
}
