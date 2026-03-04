package skillrefgo

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const (
	MaxSkillNameLength     = 64
	MaxDescriptionLength   = 1024
	MaxCompatibilityLength = 500
)

// allowedFields defines the permitted frontmatter fields per Agent Skills Spec.
var allowedFields = map[string]bool{
	"name":          true,
	"description":   true,
	"license":       true,
	"allowed-tools": true,
	"metadata":      true,
	"compatibility": true,
}

// validateName validates skill name format and directory match.
// Skill names support i18n characters (Unicode letters) plus hyphens.
// Names must be lowercase and cannot start/end with hyphens.
func validateName(name string, skillDir string) []error {
	var errs []error

	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		errs = append(errs, ErrNameEmpty)
		return errs
	}

	// NFKC normalize
	name = norm.NFKC.String(trimmed)

	if len([]rune(name)) > MaxSkillNameLength {
		errs = append(errs, fmt.Errorf(
			"%w: '%s' (%d chars, max %d)",
			ErrNameExceedsLimit, name, len([]rune(name)), MaxSkillNameLength,
		))
	}

	if name != strings.ToLower(name) {
		errs = append(errs, fmt.Errorf("%w: '%s'", ErrNameNotLowercase, name))
	}

	if strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") {
		errs = append(errs, ErrNameHyphenBoundary)
	}

	if strings.Contains(name, "--") {
		errs = append(errs, ErrNameConsecutiveHyphen)
	}

	for _, c := range name {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) && c != '-' {
			errs = append(errs, fmt.Errorf("%w: '%s'", ErrNameInvalidChars, name))
			break
		}
	}

	if skillDir != "" {
		dirName := norm.NFKC.String(filepath.Base(skillDir))
		if dirName != name {
			errs = append(errs, fmt.Errorf(
				"%w: directory '%s' vs name '%s'",
				ErrNameDirMismatch, filepath.Base(skillDir), name,
			))
		}
	}

	return errs
}

// validateDescription validates description format.
func validateDescription(description string) []error {
	var errs []error

	trimmed := strings.TrimSpace(description)
	if trimmed == "" {
		errs = append(errs, ErrDescriptionEmpty)
		return errs
	}

	if len(description) > MaxDescriptionLength {
		errs = append(errs, fmt.Errorf(
			"%w: %d chars (max %d)",
			ErrDescriptionExceeds, len(description), MaxDescriptionLength,
		))
	}

	return errs
}

// validateCompatibility validates compatibility format.
func validateCompatibility(compatibility string) []error {
	var errs []error

	if len(compatibility) > MaxCompatibilityLength {
		errs = append(errs, fmt.Errorf(
			"%w: %d chars (max %d)",
			ErrCompatibilityExceeds, len(compatibility), MaxCompatibilityLength,
		))
	}

	return errs
}

// validateMetadataFields validates that only allowed fields are present.
func validateMetadataFields(metadata map[string]interface{}) []error {
	var errs []error

	for key := range metadata {
		if !allowedFields[key] {
			errs = append(errs, fmt.Errorf("%w: %s", ErrUnexpectedFields, key))
		}
	}

	return errs
}

// ValidateMetadata validates parsed skill metadata.
// This is the core validation function that works on already-parsed metadata,
// avoiding duplicate file I/O when called from the parser.
//
// metadata: Parsed YAML frontmatter dictionary
// skillDir: Optional path to skill directory (for name-directory match check), pass "" to skip
//
// Returns a list of validation errors. Empty/nil list means valid.
func ValidateMetadata(metadata map[string]interface{}, skillDir string) []error {
	var errs []error

	errs = append(errs, validateMetadataFields(metadata)...)

	if nameVal, ok := metadata["name"]; !ok {
		errs = append(errs, ErrMissingName)
	} else {
		nameStr, isStr := nameVal.(string)
		if !isStr {
			errs = append(errs, ErrNameEmpty)
		} else {
			errs = append(errs, validateName(nameStr, skillDir)...)
		}
	}

	if descVal, ok := metadata["description"]; !ok {
		errs = append(errs, ErrMissingDescription)
	} else {
		descStr, isStr := descVal.(string)
		if !isStr {
			errs = append(errs, ErrDescriptionEmpty)
		} else {
			errs = append(errs, validateDescription(descStr)...)
		}
	}

	if compatVal, ok := metadata["compatibility"]; ok {
		compatStr, isStr := compatVal.(string)
		if !isStr {
			errs = append(errs, ErrCompatibilityNotStr)
		} else {
			errs = append(errs, validateCompatibility(compatStr)...)
		}
	}

	return errs
}

// Validate validates a skill directory.
// Checks that the skill has a valid SKILL.md with proper frontmatter,
// correct naming conventions, and required fields.
// Returns nil if valid, or an error containing all validation messages.
func Validate(skillPath string) error {
	if !DirExists(skillPath) {
		return fmt.Errorf("%w: %s", ErrPathNotExist, skillPath)
	}

	skillMd := findSkillMd(skillPath)
	if skillMd == "" {
		return ErrMissingSkillMd
	}

	contentBytes, err := os.ReadFile(skillMd)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrReadSkillMd, err)
	}

	content := string(contentBytes)
	metadata, _, err := parseFrontmatter(content)
	if err != nil {
		return err
	}

	errs := ValidateMetadata(metadata, skillPath)
	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	return nil
}
