package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"claude-go/agent/harness"
)

func parseFrontmatter(text string) (map[string]any, string) {
	// SplitAfter 保留行尾符，等价于 splitlines(keepends=True)
	lines := strings.SplitAfter(text, "\n")

	// if not lines or lines[0].rstrip("\r\n") != "---": return {}, text
	if len(lines) == 0 || strings.TrimRight(lines[0], "\r\n") != "---" {
		return map[string]any{}, text
	}

	// 找闭合行：next((i for i, line in enumerate(lines[1:], 1) if line.rstrip("\r\n") == "---"), None)
	closing := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimRight(lines[i], "\r\n") == "---" {
			closing = i
			break
		}
	}
	if closing == -1 {
		return map[string]any{}, text
	}

	frontmatter := strings.Join(lines[1:closing], "")
	body := strings.TrimSpace(strings.Join(lines[closing+1:], ""))

	metadata := map[string]any{}
	if err := yaml.Unmarshal([]byte(frontmatter), &metadata); err != nil {
		return map[string]any{}, body // except yaml.YAMLError: metadata = {}
	}
	if metadata == nil {
		metadata = map[string]any{} // yaml.safe_load(...) or {}
	}
	return metadata, body
}

// ScanSkills 等价于 _scan_skills()，启动时调用一次。
// os.ReadDir 本身按文件名排序，等价于 sorted(SKILLS_DIR.iterdir())。
func ScanSkills() {
	harness.SkillsDir = harness.WorkDir + "/.claude/skills"
	fmt.Println(harness.SkillsDir)
	entries, err := os.ReadDir(harness.SkillsDir)
	if err != nil {
		return // 目录不存在直接返回，等价于 exists() 检查
	}
	for _, d := range entries {
		if !d.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(harness.SkillsDir, d.Name(), "SKILL.md"))
		if err != nil {
			continue
		}
		text := string(raw)
		meta, _ := parseFrontmatter(text)
		name := meta["name"].(string)
		if name == "" {
			name = d.Name()
		}
		desc := meta["description"].(string)
		if desc == "" {
			// 退化：取正文第一个非空行（# 标题），等价于 raw.split("\n")[0].lstrip("#").strip()
			for _, line := range strings.Split(text, "\n") {
				if t := strings.TrimSpace(line); t != "" {
					desc = strings.TrimLeft(t, "# ")
					break
				}
			}
		}
		harness.SKILL_REGISTRY[name] = harness.Skill{Name: name, Description: desc, Content: text}
	}
}

func ListSkills() string {
	names := make([]string, 0, len(harness.SKILL_REGISTRY))
	for name := range harness.SKILL_REGISTRY {
		names = append(names, name)
	}
	sort.Strings(names)
	lines := make([]string, 0, len(names))
	for _, name := range names {
		s := harness.SKILL_REGISTRY[name]
		lines = append(lines, fmt.Sprintf("- **%s**: %s", s.Name, s.Description))
	}
	return strings.Join(lines, "\n")
}

// BuildSystem 等价于 build_system()
func BuildSystem(workdir string) string {
	return fmt.Sprintf(
		"You are a coding agent at %s. Skills available:\n%s\nUse load_skill to get full details when needed.",
		workdir, ListSkills(),
	)
}
