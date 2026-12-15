package gen

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"displacer.sh/agent-skills/internal/skill"
)

func testSkill(t *testing.T) *skill.Skill {
	t.Helper()
	s, err := skill.Parse([]byte("---\nname: demo\ndescription: \"Does a demo: quoted.\"\n---\n\n# Demo\n\nSee [the CLI](references/cli.md) and [the site](https://example.com).\n"))
	if err != nil {
		t.Fatal(err)
	}
	s.Files = map[string][]byte{
		"references/cli.md": []byte("# CLI\n\n```bash\n# a comment\n```\n"),
		"scripts/run.sh":    []byte("echo hi\n"),
	}
	return s
}

var testCatalog = Catalog{Name: "demo", Description: "d", Version: "1.0.0", Owner: Owner{Name: "o"}}

func TestFlatten_ReferencesInlined_LinksRewritten(t *testing.T) {
	got := Flatten(testSkill(t))
	for _, want := range []string{
		"See the CLI (below) and [the site](https://example.com).",
		"\n## CLI\n",
		"# a comment",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("Flatten lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "echo hi") {
		t.Error("Flatten inlined a script")
	}
}

func TestBuild_EveryTarget_WritesFiles(t *testing.T) {
	tr, err := Build(testCatalog, []*skill.Skill{testSkill(t)})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		".claude-plugin/marketplace.json",
		".claude-plugin/plugin.json",
		".codex-plugin/plugin.json",
		"gemini-extension.json",
		"rules/cline/demo.md",
		"rules/copilot/demo.instructions.md",
		"rules/cursor/demo.mdc",
		"rules/windsurf/demo.md",
	}
	if got := strings.Join(tr.Paths(), ","); got != strings.Join(want, ",") {
		t.Errorf("Paths = %s", got)
	}
	for _, p := range tr.Paths() {
		if filepath.Ext(p) == ".json" && !json.Valid(tr.Files[p]) {
			t.Errorf("%s is not valid JSON", p)
		}
	}
}

func TestBuild_RuleFrontmatter_PerAgent(t *testing.T) {
	tr, err := Build(testCatalog, []*skill.Skill{testSkill(t)})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		path, want string
	}{
		{"rules/cursor/demo.mdc", "---\ndescription: 'Does a demo: quoted.'\nalwaysApply: false\n---\n"},
		{"rules/copilot/demo.instructions.md", "---\napplyTo: '**'\nexcludeAgent: code-review\n---\n"},
		{"rules/windsurf/demo.md", "---\ntrigger: model_decision\ndescription: 'Does a demo: quoted.'\n---\n"},
		{"rules/cline/demo.md", "<!-- Generated from skills/demo"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			if got := string(tr.Files[tt.path]); !strings.HasPrefix(got, tt.want) {
				t.Errorf("%s starts:\n%s\nwant:\n%s", tt.path, got[:min(len(got), 200)], tt.want)
			}
		})
	}
}

func TestBuild_BrokenLink_Fails(t *testing.T) {
	s := testSkill(t)
	delete(s.Files, "references/cli.md")
	if _, err := Build(testCatalog, []*skill.Skill{s}); err == nil || !strings.Contains(err.Error(), "references/cli.md") {
		t.Fatalf("Build error = %v, want a broken-link error", err)
	}
}

// TestRepo_Generated_UpToDate is make check as a test, so make test fails
// when someone edits a skill and forgets to build.
func TestRepo_Generated_UpToDate(t *testing.T) {
	root := filepath.Join("..", "..")
	c, err := LoadCatalog(filepath.Join(root, "catalog.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	skills, err := skill.LoadAll(filepath.Join(root, "skills"))
	if err != nil {
		t.Fatal(err)
	}
	tr, err := Build(c, skills)
	if err != nil {
		t.Fatal(err)
	}
	diff, err := tr.Diff(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(diff) > 0 {
		t.Errorf("generated files are out of date (run make build):\n%s", strings.Join(diff, "\n"))
	}
}
