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

func TestWriteFileRejectsSymlinkReplacementOutsideRoot(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte("outside sentinel"), 0644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "memory.md")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	dirRoot, err := OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer dirRoot.Close()
	if err := WriteFile(dirRoot, root, "memory.md", []byte("changed"), 0644); err == nil {
		t.Fatal("WriteFile succeeded through symlink outside root")
	}
	got, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "outside sentinel" {
		t.Fatalf("outside sentinel changed: %q", got)
	}
}

func TestWriteFilePositiveControlWritesLegitimately(t *testing.T) {
	root := t.TempDir()
	dirRoot, err := OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer dirRoot.Close()
	if err := WriteFile(dirRoot, root, ".github/carl/memory.md", []byte("legitimate"), 0644); err != nil {
		t.Fatalf("legitimate rooted write failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(root, ".github", "carl", "memory.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "legitimate" {
		t.Fatalf("legitimate content = %q", got)
	}
}

func TestRootDirectWriteRejectsOutsideSymlink(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte("outside sentinel"), 0644); err != nil {
		t.Fatal(err)
	}
	dirRoot, err := OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer dirRoot.Close()
	// Create an absolute outside-target symlink explicitly for the boundary test.
	link := filepath.Join(root, "memory.md")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := dirRoot.WriteFile("memory.md", []byte("changed"), 0644); err == nil {
		t.Fatal("direct rooted write followed an outside symlink")
	}
	got, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "outside sentinel" {
		t.Fatalf("outside sentinel changed: %q", got)
	}
}

func TestWriteFileConcurrentSymlinkReplacementLeavesOutsideSentinel(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "memory.md")
	if err := os.WriteFile(target, []byte("inside"), 0644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte("outside sentinel"), 0644); err != nil {
		t.Fatal(err)
	}
	dirRoot, err := OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer dirRoot.Close()
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, target); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("inside"), 0644); err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 100; i++ {
			_ = os.Remove(target)
			_ = os.Symlink(outside, target)
			_ = os.Remove(target)
			_ = os.WriteFile(target, []byte("inside"), 0644)
		}
	}()
	for i := 0; i < 100; i++ {
		_ = WriteFile(dirRoot, root, "memory.md", []byte("changed"), 0644)
	}
	<-done

	got, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "outside sentinel" {
		t.Fatalf("outside sentinel changed: %q", got)
	}
}
