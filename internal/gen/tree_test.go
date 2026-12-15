package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTree_WriteThenDiff_UpToDate(t *testing.T) {
	root := t.TempDir()
	tr := NewTree("out", "top.json")
	tr.Add("out/a/b.md", []byte("b"))
	tr.Add("top.json", []byte("{}"))
	if err := tr.Write(root); err != nil {
		t.Fatal(err)
	}
	diff, err := tr.Diff(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(diff) != 0 {
		t.Fatalf("Diff = %v, want none", diff)
	}
}

func TestTree_Diff_ReportsMissingChangedStale(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "out", "old.md"), "old")
	mustWrite(t, filepath.Join(root, "out", "same.md"), "before")
	mustWrite(t, filepath.Join(root, "elsewhere.md"), "not ours")
	tr := NewTree("out")
	tr.Add("out/same.md", []byte("after"))
	tr.Add("out/new.md", []byte("new"))
	diff, err := tr.Diff(root)
	if err != nil {
		t.Fatal(err)
	}
	want := "changed: out/same.md,missing: out/new.md,stale: out/old.md"
	if got := strings.Join(diff, ","); got != want {
		t.Errorf("Diff = %s, want %s", got, want)
	}
}

func TestTree_Write_RemovesStaleAndEmptyDirs(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "out", "gone", "x.md"), "x")
	tr := NewTree("out")
	tr.Add("out/kept.md", []byte("k"))
	if err := tr.Write(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "out", "gone")); !os.IsNotExist(err) {
		t.Errorf("out/gone still there: %v", err)
	}
}

func TestTree_Add_OutsideOwned_Panics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Add outside the owned folders did not panic")
		}
	}()
	NewTree("out").Add("other/x", nil)
}

func mustWrite(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}
