package agent

import (
	"fmt"

	"claude-go/agent/harness"
	"claude-go/agent/harness/skills"
)

func BuildSystem() string {
	catalog := skills.ListSkills()
	return fmt.Sprintf(`You are a coding agent at %s. 
Skills available:
%s
Use load_skill to get full details when needed.`, harness.WorkDir, catalog)
}
