package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse_Frontmatter_Checked(t *testing.T) {
	long := strings.Repeat("x", maxDescription+1)
	tests := []struct {
		name    string
		src     string
		wantErr string
	}{
		{"valid", "---\nname: a-b\ndescription: Does a thing.\n---\n\nBody\n", ""},
		{"crlf", "---\r\nname: a\r\ndescription: d\r\n---\r\nBody\r\n", ""},
		{"no frontmatter", "Body\n", "must start with ---"},
		{"unclosed", "---\nname: a\n", "no closing ---"},
		{"missing name", "---\ndescription: d\n---\n", "name is required"},
		{"bad name", "---\nname: A_b\ndescription: d\n---\n", "lowercase"},
		{"double hyphen", "---\nname: a--b\ndescription: d\n---\n", "lowercase"},
		{"missing description", "---\nname: a\n---\n", "description is required"},
		{"long description", "---\nname: a\ndescription: " + long + "\n---\n", "longer than"},
		{"unknown key", "---\nname: a\ndescription: d\ncolor: red\n---\n", "color"},
		{"long body", "---\nname: a\ndescription: d\n---\n" + strings.Repeat("x\n", maxBodyLines+1), "lines"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := Parse([]byte(tt.src))
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Parse: %v", err)
				}
				if !strings.HasPrefix(s.Body, "Body") {
					t.Errorf("Body = %q, want it to start with Body", s.Body)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Parse error = %v, want one containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestLoad_FolderName_MustMatch(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "other")
	if err := os.MkdirAll(filepath.Join(dir, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "SKILL.md"), "---\nname: one\ndescription: d\n---\nBody\n")
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "folder") {
		t.Fatalf("Load error = %v, want a folder-name error", err)
	}
}

func TestLoad_Files_Listed(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "one")
	if err := os.MkdirAll(filepath.Join(dir, "references"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "SKILL.md"), "---\nname: one\ndescription: d\n---\nBody\n")
	write(t, filepath.Join(dir, "references", "b.md"), "b")
	write(t, filepath.Join(dir, "a.md"), "a")
	write(t, filepath.Join(dir, ".DS_Store"), "x")
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(s.FileNames(), ",")
	if got != "a.md,references/b.md" {
		t.Errorf("FileNames = %s", got)
	}
}

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}
