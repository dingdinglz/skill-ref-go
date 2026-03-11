# skill-ref-go

[中文文档](README_zh.md)

A Go implementation of the [Agent Skills Reference](https://github.com/agentskills/agentskills/tree/main/skills-ref) specification. This package provides utilities to **validate**, **parse**, and **generate prompts** from `SKILL.md` files used in the Agent Skills ecosystem.

## Installation

```bash
go get github.com/dingdinglz/skill-ref-go
```

## Quick Start

```go
import skillrefgo "github.com/dingdinglz/skill-ref-go"
```

## API Reference

### `Validate`

Validates a skill directory, checking that it contains a valid `SKILL.md` with proper YAML frontmatter, correct naming conventions, and all required fields.

```go
func Validate(skillPath string) error
```

**Parameters:**
- `skillPath` — Path to the skill directory

**Returns:** `nil` if valid, or an error containing all validation messages.

**Validation rules include:**
- Directory must contain a `SKILL.md` (or `skill.md`) file
- Frontmatter must be valid YAML enclosed in `---`
- Required fields: `name`, `description`
- Skill name must be lowercase, match the directory name, and only contain letters, digits, and hyphens
- Name max length: 64 characters; Description max length: 1024 characters

**Example:**

```go
err := skillrefgo.Validate("/path/to/my-skill")
if err != nil {
    fmt.Println("Validation failed:", err)
} else {
    fmt.Println("Skill is valid!")
}
```

---

### `ReadProperties`

Reads and parses the YAML frontmatter from a `SKILL.md` file, returning structured skill properties. This function does **not** perform full validation — use `Validate()` for that.

```go
func ReadProperties(skillDir string) (*SkillProperties, error)
```

**Parameters:**
- `skillDir` — Path to the skill directory

**Returns:** A pointer to `SkillProperties` with parsed metadata, or an error.

**`SkillProperties` struct:**

```go
type SkillProperties struct {
    Name          string            `json:"name"`
    Description   string            `json:"description"`
    License       *string           `json:"license,omitempty"`
    Compatibility *string           `json:"compatibility,omitempty"`
    AllowedTools  *string           `json:"allowed-tools,omitempty"`
    Metadata      map[string]string `json:"metadata,omitempty"`
}
```

**Example:**

```go
props, err := skillrefgo.ReadProperties("/path/to/my-skill")
if err != nil {
    log.Fatal(err)
}

fmt.Println("Name:", props.Name)
fmt.Println("Description:", props.Description)
if props.License != nil {
    fmt.Println("License:", *props.License)
}
```

---

### `ToPrompt`

Generates an `<available_skills>` XML block for inclusion in agent prompts. This XML format follows the Anthropic recommended style for Claude models.

```go
func ToPrompt(skillDirs []string) (string, error)
```

**Parameters:**
- `skillDirs` — A list of paths to skill directories

**Returns:** An XML string containing skill information, or an error.

**Example:**

```go
xml, err := skillrefgo.ToPrompt([]string{
    "/path/to/skill-a",
    "/path/to/skill-b",
})
if err != nil {
    log.Fatal(err)
}
fmt.Println(xml)
```

**Output:**

```xml
<available_skills>
<skill>
<name>skill-a</name>
<description>Description of skill A</description>
<location>/path/to/skill-a/SKILL.md</location>
</skill>
<skill>
<name>skill-b</name>
<description>Description of skill B</description>
<location>/path/to/skill-b/SKILL.md</location>
</skill>
</available_skills>
```

---

### `ValidateMetadata`

A lower-level validation function that works on already-parsed frontmatter metadata, useful when you've already parsed the YAML yourself.

```go
func ValidateMetadata(metadata map[string]interface{}, skillDir string) []error
```

## CLI Tool

A command-line tool is available in the [`cmd/`](cmd/) directory, providing `validate`, `read-properties`, and `to-prompt` commands.

See the [CLI documentation](cmd/README.md) for details.

## License

[MIT](LICENSE)
