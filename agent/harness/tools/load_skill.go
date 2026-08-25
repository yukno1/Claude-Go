package tools

import (
	"fmt"
	"strings"

	"claude-go/agent/harness"
)

func LoadSkill(name string) (string, error) {
	skill, ok := harness.SKILL_REGISTRY[name]
	if !ok {
		// 失败：列出可用技能，让模型自我纠正而不是瞎猜
		names := make([]string, 0, len(harness.SKILL_REGISTRY))
		for k := range harness.SKILL_REGISTRY {
			names = append(names, k)
		}
		return "", fmt.Errorf("skill %q not found. Available skills: %s", name, strings.Join(names, ", "))
	}
	return skill.Content, nil
}
