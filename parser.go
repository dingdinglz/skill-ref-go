package skillrefgo

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// SkillProperties holds parsed skill metadata from SKILL.md frontmatter.
type SkillProperties struct {
	Name          string            `json:"name"`
	Description   string            `json:"description"`
	License       *string           `json:"license,omitempty"`
	Compatibility *string           `json:"compatibility,omitempty"`
	AllowedTools  *string           `json:"allowed-tools,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}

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

// ReadProperties reads skill properties from SKILL.md frontmatter.
//
// This function parses the frontmatter and returns properties.
// It does NOT perform full validation. Use Validate() for that.
//
// Returns SkillProperties with parsed metadata, or an error if
// SKILL.md is missing, has invalid YAML, or required fields are missing.
func ReadProperties(skillDir string) (*SkillProperties, error) {
	skillMd := findSkillMd(skillDir)
	if skillMd == "" {
		return nil, fmt.Errorf("%w: %s", ErrMissingSkillMd, skillDir)
	}

	contentBytes, err := os.ReadFile(skillMd)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrReadSkillMd, err)
	}

	metadata, _, err := parseFrontmatter(string(contentBytes))
	if err != nil {
		return nil, err
	}

	// Check required fields exist
	nameVal, hasName := metadata["name"]
	if !hasName {
		return nil, ErrMissingName
	}
	descVal, hasDesc := metadata["description"]
	if !hasDesc {
		return nil, ErrMissingDescription
	}

	// Check required fields are non-empty strings
	nameStr, ok := nameVal.(string)
	if !ok || strings.TrimSpace(nameStr) == "" {
		return nil, ErrNameEmpty
	}
	descStr, ok := descVal.(string)
	if !ok || strings.TrimSpace(descStr) == "" {
		return nil, ErrDescriptionEmpty
	}

	props := &SkillProperties{
		Name:        strings.TrimSpace(nameStr),
		Description: strings.TrimSpace(descStr),
		Metadata:    make(map[string]string),
	}

	// Optional fields
	if v, ok := metadata["license"]; ok {
		if s, ok := v.(string); ok {
			props.License = &s
		}
	}
	if v, ok := metadata["compatibility"]; ok {
		if s, ok := v.(string); ok {
			props.Compatibility = &s
		}
	}
	if v, ok := metadata["allowed-tools"]; ok {
		if s, ok := v.(string); ok {
			props.AllowedTools = &s
		}
	}
	if v, ok := metadata["metadata"]; ok {
		if m, ok := v.(map[string]interface{}); ok {
			for k, val := range m {
				props.Metadata[k] = fmt.Sprintf("%v", val)
			}
		}
	}

	return props, nil
}
