package pathsafe

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveRejectsUnsafeRelativePaths(t *testing.T) {
	root := t.TempDir()
	tests := []string{"../sentinel", `..\sentinel`, "/tmp/sentinel", ".github/../outside", "C:/sentinel", ""}
	for _, relative := range tests {
		t.Run(relative, func(t *testing.T) {
			if _, err := Resolve(root, relative); err == nil {
				t.Fatalf("Resolve(%q) succeeded, want error", relative)
			}
		})
	}
}

func TestResolveRejectsSymlinkComponent(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	link := filepath.Join(root, ".github")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	_, err := Resolve(root, ".github/carl/memory.md")
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "symlink") {
		t.Fatalf("Resolve symlink error = %v, want symlink rejection", err)
	}
}

func TestResolveReturnsConfinementWithinRoot(t *testing.T) {
	root := t.TempDir()
	target, err := Resolve(root, ".github/carl/memory.md")
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(root, target)
	if err != nil {
		t.Fatal(err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		t.Fatalf("target escaped root: %s", target)
	}
}

func TestResolveRejectsHardLinkedFile(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("outside"), 0644); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(root, "memory.md")
	if err := os.Link(outside, inside); err != nil {
		t.Skipf("hard links unavailable: %v", err)
	}
	if _, err := Resolve(root, "memory.md"); err == nil {
		t.Fatal("Resolve succeeded for hard-linked file")
	}
}

func TestResolveFileRejectsDirectoryAsFileTarget(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "directory"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := ResolveFile(root, "directory"); err == nil {
		t.Fatal("ResolveFile succeeded for directory file target")
	}
}
