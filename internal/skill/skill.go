// Package skill reads a skill's source: a folder holding SKILL.md, in the
// Agent Skills format, and any files it refers to.
package skill

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Limits from the Agent Skills specification.
const (
	maxName          = 64
	maxDescription   = 1024
	maxCompatibility = 500
	maxBodyLines     = 500
)

var nameRE = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Meta is a skill's frontmatter: the Agent Skills fields and nothing else,
// so a source folder is itself a skill every SKILL.md reader loads.
type Meta struct {
	Name          string            `yaml:"name"`
	Description   string            `yaml:"description"`
	License       string            `yaml:"license,omitempty"`
	Compatibility string            `yaml:"compatibility,omitempty"`
	Metadata      map[string]string `yaml:"metadata,omitempty"`
	AllowedTools  string            `yaml:"allowed-tools,omitempty"`
}

// Skill is one skill's source.
type Skill struct {
	Meta
	// Body is SKILL.md after its frontmatter.
	Body string
	// Files are the folder's other files, by slash path relative to the
	// folder, sorted.
	Files map[string][]byte
}

// FileNames is Files' paths, sorted.
func (s *Skill) FileNames() []string {
	names := make([]string, 0, len(s.Files))
	for n := range s.Files {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Load reads the skill in dir. The folder's name must be the skill's name.
func Load(dir string) (*Skill, error) {
	src, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
	if err != nil {
		return nil, err
	}
	s, err := Parse(src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}
	if base := filepath.Base(dir); base != s.Name {
		return nil, fmt.Errorf("%s: name %q must match the folder's name", dir, s.Name)
	}
	s.Files = map[string][]byte{}
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "SKILL.md" || strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		s.Files[rel] = b
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s, nil
}

// LoadAll reads every skill folder in root, sorted by name.
func LoadAll(root string) ([]*Skill, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var skills []*Skill
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		s, err := Load(filepath.Join(root, e.Name()))
		if err != nil {
			return nil, err
		}
		skills = append(skills, s)
	}
	if len(skills) == 0 {
		return nil, fmt.Errorf("no skills in %s", root)
	}
	return skills, nil
}

// Parse splits SKILL.md into its frontmatter and body and checks the
// frontmatter.
func Parse(src []byte) (*Skill, error) {
	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
	rest, ok := bytes.CutPrefix(src, []byte("---\n"))
	if !ok {
		return nil, errors.New("SKILL.md must start with --- frontmatter")
	}
	fm, body, ok := bytes.Cut(rest, []byte("\n---\n"))
	if !ok {
		return nil, errors.New("SKILL.md's frontmatter has no closing ---")
	}
	var m Meta
	dec := yaml.NewDecoder(bytes.NewReader(fm))
	dec.KnownFields(true)
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("frontmatter: %w", err)
	}
	if err := m.check(); err != nil {
		return nil, err
	}
	b := strings.TrimLeft(string(body), "\n")
	if n := strings.Count(b, "\n"); n > maxBodyLines {
		return nil, fmt.Errorf("body is %d lines; keep it under %d and move detail to references/", n, maxBodyLines)
	}
	return &Skill{Meta: m, Body: b}, nil
}

// check reports every problem with the frontmatter at once.
func (m Meta) check() error {
	var errs []error
	switch {
	case m.Name == "":
		errs = append(errs, errors.New("name is required"))
	case len(m.Name) > maxName:
		errs = append(errs, fmt.Errorf("name is longer than %d characters", maxName))
	case !nameRE.MatchString(m.Name):
		errs = append(errs, fmt.Errorf("name %q must be lowercase letters, digits and single hyphens", m.Name))
	}
	switch {
	case strings.TrimSpace(m.Description) == "":
		errs = append(errs, errors.New("description is required"))
	case len(m.Description) > maxDescription:
		errs = append(errs, fmt.Errorf("description is longer than %d characters", maxDescription))
	}
	if len(m.Compatibility) > maxCompatibility {
		errs = append(errs, fmt.Errorf("compatibility is longer than %d characters", maxCompatibility))
	}
	return errors.Join(errs...)
}
