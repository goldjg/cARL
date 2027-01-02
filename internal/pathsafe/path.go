// Package pathsafe provides repository-relative path validation.
package pathsafe

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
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
	components := strings.Split(filepath.FromSlash(relative), string(filepath.Separator))
	for i, component := range components {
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
		if i < len(components)-1 {
			if !info.IsDir() {
				return "", fmt.Errorf("path %q has non-directory component %q", relative, current)
			}
			if err := rejectMountBoundary(current, info); err != nil {
				return "", fmt.Errorf("path %q: %w", relative, err)
			}
			continue
		}
		if info.Mode().IsRegular() {
			if count, ok := linkCount(info); ok && count > 1 {
				return "", fmt.Errorf("path %q resolves to a hard-linked file %q", relative, current)
			}
		} else if info.Mode()&os.ModeNamedPipe != 0 ||
			info.Mode()&os.ModeSocket != 0 ||
			info.Mode()&os.ModeDevice != 0 ||
			info.Mode()&os.ModeCharDevice != 0 {
			return "", fmt.Errorf("path %q resolves to non-regular file %q", relative, current)
		}
	}
	return target, nil
}

// OpenRoot opens a repository directory handle. The root itself must not be a
// symlink. Mutation methods on the returned os.Root are confined to this
// directory tree and preserve that confinement across ordinary root writes.
//
// The handle establishes descendant identity after opening, but this helper
// cannot establish identity for an already-replaced root or its ancestor
// path. Callers must trust the repository-root argument and privileged
// environments must externally control ancestor/root replacement.
func OpenRoot(rootDir string) (*os.Root, error) {
	rootAbs, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, fmt.Errorf("resolve repository root: %w", err)
	}
	info, err := os.Lstat(rootAbs)
	if err != nil {
		return nil, fmt.Errorf("inspect repository root: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("repository root %q is a symlink", rootAbs)
	}
	root, err := os.OpenRoot(rootAbs)
	if err != nil {
		return nil, fmt.Errorf("open repository root: %w", err)
	}
	return root, nil
}

// WriteFile validates and writes relative using a directory-rooted handle.
// It does not replace Resolve/ResolveFile policy; it adds an I/O boundary.
// ResolveFile is performed against rootDir, while the actual access uses the
// already-open root handle. Hard-link and mount policy races remain residual
// and require external enforcement in privileged environments.
func WriteFile(root *os.Root, rootDir, relative string, data []byte, perm os.FileMode) error {
	if _, err := ResolveWithin(root, relative); err != nil {
		return err
	}
	// Keep rootDir in the signature for compatibility with callers while the
	// policy and access checks both operate on the same rooted handle.
	_ = rootDir
	dir := filepath.ToSlash(filepath.Dir(relative))
	if dir != "." {
		if err := root.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return root.WriteFile(filepath.ToSlash(relative), data, perm)
}

// ResolveWithin validates a canonical relative path against the already-open
// repository root handle. Policy inspection and subsequent rooted access share
// that handle, avoiding the separate ordinary-path reference used by Resolve.
func ResolveWithin(root *os.Root, relative string) (string, error) {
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

	components := strings.Split(filepath.ToSlash(relative), "/")
	current := ""
	for i, component := range components {
		current = filepath.ToSlash(filepath.Join(current, component))
		info, err := root.Lstat(current)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return "", fmt.Errorf("inspect rooted path %q: %w", relative, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("path %q traverses symlink %q", relative, current)
		}
		if i < len(components)-1 {
			if !info.IsDir() {
				return "", fmt.Errorf("path %q has non-directory component %q", relative, current)
			}
			continue
		}
		if info.Mode().IsRegular() {
			if count, ok := linkCount(info); ok && count > 1 {
				return "", fmt.Errorf("path %q resolves to a hard-linked file %q", relative, current)
			}
		} else if info.Mode()&os.ModeNamedPipe != 0 ||
			info.Mode()&os.ModeSocket != 0 ||
			info.Mode()&os.ModeDevice != 0 ||
			info.Mode()&os.ModeCharDevice != 0 {
			return "", fmt.Errorf("path %q resolves to non-regular file %q", relative, current)
		} else if !info.IsDir() {
			return "", fmt.Errorf("path %q resolves to non-regular file %q", relative, current)
		} else {
			return "", fmt.Errorf("path %q resolves to directory %q", relative, current)
		}
	}
	return relative, nil
}

// ResolveFile additionally requires an existing final target to be a regular
// file. For a missing target, Resolve validates its repository-relative path.
func ResolveFile(rootDir, relative string) (string, error) {
	target, err := Resolve(rootDir, relative)
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(target)
	if err != nil {
		if os.IsNotExist(err) {
			return target, nil
		}
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("path %q resolves to non-regular file %q", relative, target)
	}
	return target, nil
}

func rejectMountBoundary(current string, info fs.FileInfo) error {
	parent := filepath.Dir(current)
	parentInfo, err := os.Lstat(parent)
	if err != nil {
		return err
	}
	parentDev, parentOK := deviceID(parentInfo)
	currentDev, currentOK := deviceID(info)
	if parentOK && currentOK && parentDev != currentDev {
		return fmt.Errorf("component %q crosses a mount boundary", current)
	}
	return nil
}

func linkCount(info fs.FileInfo) (uint64, bool) {
	return uintField(info, "Nlink")
}

func deviceID(info fs.FileInfo) (uint64, bool) {
	return uintField(info, "Dev")
}

func uintField(info fs.FileInfo, name string) (uint64, bool) {
	sys := reflect.ValueOf(info.Sys())
	if !sys.IsValid() {
		return 0, false
	}
	if sys.Kind() == reflect.Pointer {
		if sys.IsNil() {
			return 0, false
		}
		sys = sys.Elem()
	}
	if sys.Kind() != reflect.Struct {
		return 0, false
	}
	field := sys.FieldByName(name)
	if !field.IsValid() {
		return 0, false
	}
	switch field.Kind() {
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return field.Uint(), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		value := field.Int()
		if value < 0 {
			return 0, false
		}
		return uint64(value), true
	default:
		return 0, false
	}
}
