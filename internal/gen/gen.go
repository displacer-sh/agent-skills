package gen

import (
	"errors"
	"fmt"
	"path"

	"displacer.sh/agent-skills/internal/skill"
)

// Target is one agent's output.
type Target struct {
	// Agent is the agent's product name.
	Agent string
	// Write adds the agent's files to the tree.
	Write func(t *Tree, c Catalog, skills []*skill.Skill)
}

// Targets are the agents' outputs beyond skills/ itself, which every
// agent that reads SKILL.md loads as it is.
var Targets = []Target{
	{"Claude Code", claudePlugin},
	{"Codex", codexPlugin},
	{"Gemini CLI", geminiExt},
	{"Cursor", cursorRules},
	{"GitHub Copilot", copilotInstructions},
	{"Windsurf", windsurfRules},
	{"Cline", clineRules},
}

// Owned is what the build writes and nothing else does.
var Owned = []string{".claude-plugin", ".codex-plugin", "gemini-extension.json", "rules"}

// Build is every target's files for the skills.
func Build(c Catalog, skills []*skill.Skill) (*Tree, error) {
	if err := checkLinks(skills); err != nil {
		return nil, err
	}
	t := NewTree(Owned...)
	for _, tg := range Targets {
		tg.Write(t, c, skills)
	}
	return t, nil
}

// checkLinks reports links in a skill's body to files its folder doesn't
// hold, which would break in every agent.
func checkLinks(skills []*skill.Skill) error {
	var errs []error
	for _, s := range skills {
		for _, l := range Links(s) {
			if _, ok := s.Files[path.Clean(l)]; !ok {
				errs = append(errs, fmt.Errorf("skills/%s: link to %s, which the folder doesn't hold", s.Name, l))
			}
		}
	}
	return errors.Join(errs...)
}
