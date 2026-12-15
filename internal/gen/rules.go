package gen

import (
	"fmt"
	"path"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"

	"displacer.sh/agent-skills/internal/skill"
)

// linkRE matches a Markdown link: its text and its target.
var linkRE = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)

// Links is the relative links in a skill's body that point into its
// folder, by target.
func Links(s *skill.Skill) []string {
	var out []string
	for _, m := range linkRE.FindAllStringSubmatch(s.Body, -1) {
		if local(m[2]) {
			out = append(out, m[2])
		}
	}
	return out
}

func local(target string) bool {
	return !strings.Contains(target, "://") && !strings.HasPrefix(target, "#") && !strings.HasPrefix(target, "mailto:")
}

// Flatten is a skill as one Markdown document, for agents whose rules are
// single files: the body, then each Markdown file in the folder with its
// headings one level down. A link to one of those files becomes its text.
// Other files (scripts, assets) are left out.
func Flatten(s *skill.Skill) string {
	var b strings.Builder
	body := linkRE.ReplaceAllStringFunc(s.Body, func(m string) string {
		sub := linkRE.FindStringSubmatch(m)
		if _, ok := s.Files[sub[2]]; ok && path.Ext(sub[2]) == ".md" {
			return sub[1] + " (below)"
		}
		return m
	})
	b.WriteString(strings.TrimRight(body, "\n"))
	b.WriteString("\n")
	for _, name := range s.FileNames() {
		if path.Ext(name) != ".md" {
			continue
		}
		b.WriteString("\n")
		b.WriteString(demote(strings.TrimRight(string(s.Files[name]), "\n")))
		b.WriteString("\n")
	}
	return b.String()
}

// demote puts every heading one level down, outside fenced code.
func demote(md string) string {
	lines := strings.Split(md, "\n")
	fenced := false
	for i, l := range lines {
		if strings.HasPrefix(l, "```") {
			fenced = !fenced
		}
		if !fenced && strings.HasPrefix(l, "#") {
			lines[i] = "#" + l
		}
	}
	return strings.Join(lines, "\n")
}

// notice says where a rule file comes from, as an HTML comment, which the
// agents leave out of what the model reads or ignore.
func notice(s *skill.Skill) string {
	return fmt.Sprintf("<!-- Generated from skills/%s by skillgen. Edit the source, then run make build. -->\n\n", s.Name)
}

// frontmatter is v as a YAML frontmatter block. It panics on a value that
// can't be encoded, which only a programming error makes.
func frontmatter(v any) string {
	b, err := yaml.Marshal(v)
	if err != nil {
		panic(err)
	}
	return "---\n" + string(b) + "---\n"
}

type cursorRule struct {
	Description string `yaml:"description"`
	AlwaysApply bool   `yaml:"alwaysApply"`
}

// cursorRules writes a Cursor rule per skill that the agent applies when
// the description matches the task.
func cursorRules(t *Tree, _ Catalog, skills []*skill.Skill) {
	for _, s := range skills {
		fm := frontmatter(cursorRule{Description: s.Description})
		t.Add("rules/cursor/"+s.Name+".mdc", []byte(fm+"\n"+notice(s)+Flatten(s)))
	}
}

type copilotInstr struct {
	ApplyTo      string `yaml:"applyTo"`
	ExcludeAgent string `yaml:"excludeAgent"`
}

// copilotInstructions writes a Copilot instructions file per skill for
// every file, kept from code review, which runs nothing.
func copilotInstructions(t *Tree, _ Catalog, skills []*skill.Skill) {
	for _, s := range skills {
		fm := frontmatter(copilotInstr{ApplyTo: "**", ExcludeAgent: "code-review"})
		t.Add("rules/copilot/"+s.Name+".instructions.md", []byte(fm+"\n"+notice(s)+Flatten(s)))
	}
}

type windsurfRule struct {
	Trigger     string `yaml:"trigger"`
	Description string `yaml:"description"`
}

// windsurfRules writes a Windsurf (Devin) rule per skill that the model
// applies when the description matches the task.
func windsurfRules(t *Tree, _ Catalog, skills []*skill.Skill) {
	for _, s := range skills {
		fm := frontmatter(windsurfRule{Trigger: "model_decision", Description: s.Description})
		t.Add("rules/windsurf/"+s.Name+".md", []byte(fm+"\n"+notice(s)+Flatten(s)))
	}
}

// clineRules writes a Cline rule per skill. Without frontmatter Cline
// always applies it.
func clineRules(t *Tree, _ Catalog, skills []*skill.Skill) {
	for _, s := range skills {
		t.Add("rules/cline/"+s.Name+".md", []byte(notice(s)+Flatten(s)))
	}
}
