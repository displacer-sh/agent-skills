// Package gen turns skills into each agent's files.
package gen

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Tree is generated files by slash path relative to the repository's root,
// and the folders the build owns: every file in an owned folder is
// generated, so one the build no longer writes is stale.
type Tree struct {
	Files map[string][]byte
	Owned []string
}

// NewTree is an empty tree that owns the given folders.
func NewTree(owned ...string) *Tree {
	return &Tree{Files: map[string][]byte{}, Owned: owned}
}

// Add puts a file in the tree. Adding one path twice is a bug in a target.
func (t *Tree) Add(p string, b []byte) {
	if _, ok := t.Files[p]; ok {
		panic(fmt.Sprintf("gen: %s written twice", p))
	}
	if !t.owns(p) {
		panic(fmt.Sprintf("gen: %s is outside the owned folders", p))
	}
	t.Files[p] = b
}

func (t *Tree) owns(p string) bool {
	for _, o := range t.Owned {
		if p == o || strings.HasPrefix(p, o+"/") {
			return true
		}
	}
	return false
}

// Paths is the tree's files, sorted.
func (t *Tree) Paths() []string {
	ps := make([]string, 0, len(t.Files))
	for p := range t.Files {
		ps = append(ps, p)
	}
	sort.Strings(ps)
	return ps
}

// existing is the files on disk under root that the tree owns.
func (t *Tree) existing(root string) (map[string]bool, error) {
	have := map[string]bool{}
	for _, o := range t.Owned {
		full := filepath.Join(root, filepath.FromSlash(o))
		info, err := os.Stat(full)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			have[o] = true
			continue
		}
		err = filepath.WalkDir(full, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, err := filepath.Rel(root, p)
			have[filepath.ToSlash(rel)] = true
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	return have, nil
}

// Write puts the tree under root and removes stale files in its folders.
func (t *Tree) Write(root string) error {
	have, err := t.existing(root)
	if err != nil {
		return err
	}
	for p := range have {
		if _, ok := t.Files[p]; !ok {
			if err := os.Remove(filepath.Join(root, filepath.FromSlash(p))); err != nil {
				return err
			}
		}
	}
	for _, p := range t.Paths() {
		full := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, t.Files[p], 0o644); err != nil {
			return err
		}
	}
	return removeEmptyDirs(root, t.Owned)
}

// Diff lists how the files under root differ from the tree: missing,
// changed and stale files, sorted. None means up to date.
func (t *Tree) Diff(root string) ([]string, error) {
	have, err := t.existing(root)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, p := range t.Paths() {
		if !have[p] {
			out = append(out, "missing: "+p)
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(b, t.Files[p]) {
			out = append(out, "changed: "+p)
		}
	}
	for p := range have {
		if _, ok := t.Files[p]; !ok {
			out = append(out, "stale: "+p)
		}
	}
	sort.Strings(out)
	return out, nil
}

// removeEmptyDirs removes folders left empty under the owned ones,
// deepest first.
func removeEmptyDirs(root string, owned []string) error {
	for _, o := range owned {
		full := filepath.Join(root, filepath.FromSlash(o))
		var dirs []string
		err := filepath.WalkDir(full, func(p string, d fs.DirEntry, err error) error {
			if os.IsNotExist(err) {
				return fs.SkipAll
			}
			if err == nil && d.IsDir() {
				dirs = append(dirs, p)
			}
			return err
		})
		if err != nil {
			return err
		}
		for i := len(dirs) - 1; i >= 0; i-- {
			if entries, err := os.ReadDir(dirs[i]); err == nil && len(entries) == 0 {
				if err := os.Remove(dirs[i]); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
