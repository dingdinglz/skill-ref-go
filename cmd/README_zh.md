# skill-ref-go CLI

[English](README.md)

用于处理 [Agent Skills](https://github.com/agentskills/agentskills/tree/main/skills-ref) `SKILL.md` 文件的命令行工具。

## 构建

```bash
cd cmd
go build -o skill-ref-go .
```

## 命令

### `validate`

验证 skill 目录。检查目录中是否包含有效的 `SKILL.md`，包括正确的 frontmatter、命名规范和必填字段。

```bash
skill-ref-go validate [skill_path]
```

可以传入 skill 目录路径，也可以直接传入 `SKILL.md` 文件路径。

**退出码：**
| 代码 | 含义 |
|------|------|
| 0    | Skill 有效 |
| 1    | 存在验证错误 |

**示例：**

```bash
# 验证 skill 目录
skill-ref-go validate ./my-skill

# 直接指向 SKILL.md 文件
skill-ref-go validate ./my-skill/SKILL.md
```

**输出（成功）：**

```
Valid skill: /absolute/path/to/my-skill
```

**输出（失败）：**

```
Validation failed for /absolute/path/to/my-skill:
  - Skill name must be lowercase
  - Directory name must match skill name: directory 'My-Skill' vs name 'my-skill'
```

---

### `read-properties`

读取 `SKILL.md` frontmatter 中的 skill 属性，并以格式化 JSON 输出。

```bash
skill-ref-go read-properties [skill_path]
```

**退出码：**
| 代码 | 含义 |
|------|------|
| 0    | 成功 |
| 1    | 解析错误 |

**示例：**

```bash
skill-ref-go read-properties ./my-skill
```

**输出：**

```json
{
  "name": "my-skill",
  "description": "一个有用的 agent skill",
  "license": "MIT"
}
```

---

### `to-prompt`

生成 `<available_skills>` XML，用于 agent prompt。支持一个或多个 skill 目录。

```bash
skill-ref-go to-prompt [skill_paths...]
```

**退出码：**
| 代码 | 含义 |
|------|------|
| 0    | 成功 |
| 1    | 错误 |

**示例：**

```bash
# 单个 skill
skill-ref-go to-prompt ./my-skill

# 多个 skill
skill-ref-go to-prompt ./skill-a ./skill-b ./skill-c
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

## 许可证

[MIT](../LICENSE)
