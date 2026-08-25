package harness

// WorkDir 是全局工作目录，调用方应在 init 或启动时设置。
var WorkDir string

var SKILL_REGISTRY = map[string]Skill{}
var SkillsDir string
