package skillrefgo

import "errors"

// Parser errors
var (
	ErrFrontmatterMissing    = errors.New("SKILL.md must start with YAML frontmatter (---)")
	ErrFrontmatterNotClosed  = errors.New("SKILL.md frontmatter not properly closed with ---")
	ErrInvalidYAML           = errors.New("Invalid YAML in frontmatter")
	ErrFrontmatterNotMap     = errors.New("SKILL.md frontmatter must be a YAML mapping")
	ErrPathNotExist          = errors.New("Path does not exist")
	ErrNotDirectory          = errors.New("Not a directory")
	ErrMissingSkillMd        = errors.New("Missing required file: SKILL.md")
	ErrReadSkillMd           = errors.New("Failed to read SKILL.md")
	ErrNameEmpty             = errors.New("Field 'name' must be a non-empty string")
	ErrNameExceedsLimit      = errors.New("Skill name exceeds character limit")
	ErrNameNotLowercase      = errors.New("Skill name must be lowercase")
	ErrNameHyphenBoundary    = errors.New("Skill name cannot start or end with a hyphen")
	ErrNameConsecutiveHyphen = errors.New("Skill name cannot contain consecutive hyphens")
	ErrNameInvalidChars      = errors.New("Skill name contains invalid characters. Only letters, digits, and hyphens are allowed")
	ErrNameDirMismatch       = errors.New("Directory name must match skill name")
	ErrDescriptionEmpty      = errors.New("Field 'description' must be a non-empty string")
	ErrDescriptionExceeds    = errors.New("Description exceeds character limit")
	ErrCompatibilityNotStr   = errors.New("Field 'compatibility' must be a string")
	ErrCompatibilityExceeds  = errors.New("Compatibility exceeds character limit")
	ErrMissingName           = errors.New("Missing required field in frontmatter: name")
	ErrMissingDescription    = errors.New("Missing required field in frontmatter: description")
	ErrUnexpectedFields      = errors.New("Unexpected fields in frontmatter")

	// Prompt errors
	ErrSkillMdNotFound = errors.New("SKILL.md not found in skill directory")
)
