# skill-ref-go

[English](README.md)

[Agent Skills Reference](https://github.com/agentskills/agentskills/tree/main/skills-ref) 规范的 Go 实现。该包提供了对 Agent Skills 生态系统中 `SKILL.md` 文件的**验证**、**解析**和**生成 Prompt** 的工具。

## 安装

```bash
go get github.com/dingdinglz/skill-ref-go
```

## 快速开始

```go
import skillrefgo "github.com/dingdinglz/skill-ref-go"
```

## API 参考

### `Validate`

验证一个 skill 目录，检查其中是否包含有效的 `SKILL.md` 文件，包括正确的 YAML frontmatter、命名规范和必填字段。

```go
func Validate(skillPath string) error
```

**参数：**
- `skillPath` — skill 目录的路径

**返回值：** 验证通过返回 `nil`，否则返回包含所有验证错误信息的 error。

**验证规则包括：**
- 目录中必须包含 `SKILL.md`（或 `skill.md`）文件
- Frontmatter 必须是用 `---` 包裹的有效 YAML
- 必填字段：`name`、`description`
- Skill 名称必须小写，与目录名一致，仅允许字母、数字和连字符
- 名称最大长度：64 字符；描述最大长度：1024 字符

**示例：**

```go
err := skillrefgo.Validate("/path/to/my-skill")
if err != nil {
    fmt.Println("验证失败:", err)
} else {
    fmt.Println("Skill 验证通过!")
}
```

---

### `ReadProperties`

读取并解析 `SKILL.md` 文件中的 YAML frontmatter，返回结构化的 skill 属性。该函数**不执行**完整验证 — 如需验证请使用 `Validate()`。

```go
func ReadProperties(skillDir string) (*SkillProperties, error)
```

**参数：**
- `skillDir` — skill 目录的路径

**返回值：** 指向 `SkillProperties` 的指针（包含解析后的元数据），或返回 error。

**`SkillProperties` 结构体：**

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

**示例：**

```go
props, err := skillrefgo.ReadProperties("/path/to/my-skill")
if err != nil {
    log.Fatal(err)
}

fmt.Println("名称:", props.Name)
fmt.Println("描述:", props.Description)
if props.License != nil {
    fmt.Println("许可证:", *props.License)
}
```

---

### `ToPrompt`

生成 `<available_skills>` XML 块，用于嵌入 agent prompt 中。该 XML 格式遵循 Anthropic 为 Claude 模型推荐的格式。

```go
func ToPrompt(skillDirs []string) (string, error)
```

**参数：**
- `skillDirs` — skill 目录路径列表

**返回值：** 包含 skill 信息的 XML 字符串，或返回 error。

**示例：**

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

**输出：**

```xml
<available_skills>
<skill>
<name>skill-a</name>
<description>Skill A 的描述</description>
<location>/path/to/skill-a/SKILL.md</location>
</skill>
<skill>
<name>skill-b</name>
<description>Skill B 的描述</description>
<location>/path/to/skill-b/SKILL.md</location>
</skill>
</available_skills>
```

---

### `ValidateMetadata`

底层验证函数，直接对已解析的 frontmatter 元数据进行验证。适用于你已经自行解析 YAML 的场景。

```go
func ValidateMetadata(metadata map[string]interface{}, skillDir string) []error
```

## CLI 工具

在 [`cmd/`](cmd/) 目录下提供了一个命令行工具，包含 `validate`、`read-properties` 和 `to-prompt` 命令。

详见 [CLI 文档](cmd/README.md)。

## 许可证

[MIT](LICENSE)
