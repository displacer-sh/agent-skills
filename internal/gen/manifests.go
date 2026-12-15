package gen

import (
	"bytes"
	"encoding/json"

	"displacer.sh/agent-skills/internal/skill"
)

// pluginManifest is the plugin.json Claude Code and Codex share. Both find
// skills in the plugin's skills/ folder, which is this repository's.
type pluginManifest struct {
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Description string   `json:"description"`
	Author      Owner    `json:"author"`
	Homepage    string   `json:"homepage,omitempty"`
	Repository  string   `json:"repository,omitempty"`
	License     string   `json:"license,omitempty"`
	Keywords    []string `json:"keywords,omitempty"`
}

type marketplacePlugin struct {
	Name        string `json:"name"`
	Source      string `json:"source"`
	Description string `json:"description"`
	Version     string `json:"version"`
	Category    string `json:"category"`
}

type marketplaceMeta struct {
	Description string `json:"description"`
	Version     string `json:"version"`
}

// marketplace is Claude Code's .claude-plugin/marketplace.json, which Codex
// also reads. It lists one plugin: this repository's root.
type marketplace struct {
	Name     string              `json:"name"`
	Owner    Owner               `json:"owner"`
	Metadata marketplaceMeta     `json:"metadata"`
	Plugins  []marketplacePlugin `json:"plugins"`
}

// geminiExtension is gemini-extension.json. Gemini CLI loads the
// extension's skills/ folder, which is this repository's.
type geminiExtension struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
}

func (c Catalog) plugin() pluginManifest {
	return pluginManifest{
		Name: c.Name, Version: c.Version, Description: c.Description, Author: c.Owner,
		Homepage: c.Homepage, Repository: c.Repository, License: c.License, Keywords: c.Keywords,
	}
}

// claudePlugin writes the Claude Code plugin and its marketplace.
func claudePlugin(t *Tree, c Catalog, _ []*skill.Skill) {
	t.Add(".claude-plugin/plugin.json", jsonFile(c.plugin()))
	t.Add(".claude-plugin/marketplace.json", jsonFile(marketplace{
		Name:     c.Name,
		Owner:    c.Owner,
		Metadata: marketplaceMeta{Description: c.Description, Version: c.Version},
		Plugins: []marketplacePlugin{{
			Name: c.Name, Source: "./", Description: c.Description, Version: c.Version, Category: "development",
		}},
	}))
}

// codexPlugin writes the Codex plugin manifest.
func codexPlugin(t *Tree, c Catalog, _ []*skill.Skill) {
	t.Add(".codex-plugin/plugin.json", jsonFile(c.plugin()))
}

// geminiExt writes the Gemini CLI extension manifest.
func geminiExt(t *Tree, c Catalog, _ []*skill.Skill) {
	t.Add("gemini-extension.json", jsonFile(geminiExtension{Name: c.Name, Version: c.Version, Description: c.Description}))
}

// jsonFile is v as indented JSON with a final newline. It panics on a
// value that can't be encoded, which only a programming error makes.
func jsonFile(v any) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		panic(err)
	}
	return buf.Bytes()
}
