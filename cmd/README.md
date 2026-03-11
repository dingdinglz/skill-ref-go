# skill-ref-go CLI

[中文文档](README_zh.md)

Command-line tool for working with [Agent Skills](https://github.com/agentskills/agentskills/tree/main/skills-ref) `SKILL.md` files.

## Build

```bash
cd cmd
go build -o skill-ref-go .
```

## Commands

### `validate`

Validate a skill directory. Checks that the skill has a valid `SKILL.md` with proper frontmatter, correct naming conventions, and required fields.

```bash
skill-ref-go validate [skill_path]
```

You can pass either the skill directory or the `SKILL.md` file path directly.

**Exit codes:**
| Code | Meaning |
|------|---------|
| 0    | Valid skill |
| 1    | Validation errors found |

**Examples:**

```bash
# Validate a skill directory
skill-ref-go validate ./my-skill

# Validate by pointing to SKILL.md directly
skill-ref-go validate ./my-skill/SKILL.md
```

**Output (success):**

```
Valid skill: /absolute/path/to/my-skill
```

**Output (failure):**

```
Validation failed for /absolute/path/to/my-skill:
  - Skill name must be lowercase
  - Directory name must match skill name: directory 'My-Skill' vs name 'my-skill'
```

---

### `read-properties`

Read and print skill properties from the `SKILL.md` frontmatter as formatted JSON.

```bash
skill-ref-go read-properties [skill_path]
```

**Exit codes:**
| Code | Meaning |
|------|---------|
| 0    | Success |
| 1    | Parse error |

**Example:**

```bash
skill-ref-go read-properties ./my-skill
```

**Output:**

```json
{
  "name": "my-skill",
  "description": "A useful skill for agents",
  "license": "MIT"
}
```

---

### `to-prompt`

Generate `<available_skills>` XML for agent prompts. Accepts one or more skill directories.

```bash
skill-ref-go to-prompt [skill_paths...]
```

**Exit codes:**
| Code | Meaning |
|------|---------|
| 0    | Success |
| 1    | Error |

**Examples:**

```bash
# Single skill
skill-ref-go to-prompt ./my-skill

# Multiple skills
skill-ref-go to-prompt ./skill-a ./skill-b ./skill-c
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

## License

[MIT](../LICENSE)
