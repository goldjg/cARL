// Package pathsafe provides repository-relative filesystem confinement.
package pathsafe

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Resolve verifies that relative is a canonical repository-relative path,
// remains beneath rootDir, and has no existing symlink component.
func Resolve(rootDir, relative string) (string, error) {
	if relative == "" {
		return "", fmt.Errorf("empty repository-relative path")
	}
	if strings.Contains(relative, `\`) {
		return "", fmt.Errorf("path %q contains a backslash", relative)
	}
	if filepath.IsAbs(relative) || path.IsAbs(relative) {
		return "", fmt.Errorf("path %q is absolute", relative)
	}
	clean := path.Clean(relative)
	if clean == "." || clean != relative || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("path %q is not canonical", relative)
	}
	if strings.Contains(relative, ":") {
		return "", fmt.Errorf("path %q contains a volume separator", relative)
	}

	rootAbs, err := filepath.Abs(rootDir)
	if err != nil {
		return "", fmt.Errorf("resolve repository root: %w", err)
	}
	rootInfo, err := os.Lstat(rootAbs)
	if err != nil {
		return "", fmt.Errorf("inspect repository root: %w", err)
	}
	if rootInfo.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("repository root %q is a symlink", rootAbs)
	}

	target := filepath.Join(rootAbs, filepath.FromSlash(relative))
	rel, err := filepath.Rel(rootAbs, target)
	if err != nil {
		return "", fmt.Errorf("resolve path %q: %w", relative, err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes repository root", relative)
	}

	current := rootAbs
	for _, component := range strings.Split(filepath.FromSlash(relative), string(filepath.Separator)) {
		current = filepath.Join(current, component)
		info, statErr := os.Lstat(current)
		if statErr != nil {
			if os.IsNotExist(statErr) {
				continue
			}
			return "", fmt.Errorf("inspect path %q: %w", relative, statErr)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("path %q traverses symlink %q", relative, current)
		}
	}
	return target, nil
}
