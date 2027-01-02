// Package manifest manages the cARL runtime manifest (.github/carl/runtime.json).
// runtime.json is the authoritative source of truth for installed runtime state.
// It must never be modified by repair or any command other than init.
package manifest

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/goldjg/carl/internal/pathsafe"
)

// FileName is the path of the runtime manifest relative to the repository root.
const FileName = ".github/carl/runtime.json"

// Runtime is the cARL runtime manifest.
type Runtime struct {
	RuntimeVersion   string    `json:"runtimeVersion"`
	Source           string    `json:"source"`
	SourceTag        string    `json:"sourceTag"`
	SourceCommit     string    `json:"sourceCommit"`
	InstalledAt      time.Time `json:"installedAt"`
	ManagedArtifacts []string  `json:"managedArtifacts"`
}

// Read reads and parses the runtime manifest at rootDir/FileName.
func Read(rootDir string) (*Runtime, error) {
	path := filepath.Join(rootDir, FileName)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r Runtime
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Write serialises and writes the runtime manifest to rootDir/FileName.
// It creates the parent directory if it does not exist.
func Write(rootDir string, r *Runtime) error {
	dirRoot, err := pathsafe.OpenRoot(rootDir)
	if err != nil {
		return err
	}
	defer dirRoot.Close()
	data, err := marshal(r)
	if err != nil {
		return err
	}
	return pathsafe.WriteFile(dirRoot, rootDir, FileName, data, 0644)
}

// WriteNew serialises and creates the runtime manifest without replacing an
// existing file. It is used when an explicit installation or adoption must
// not race with, or overwrite, another manifest creator.
func WriteNew(rootDir string, r *Runtime) error {
	if _, err := pathsafe.ResolveFile(rootDir, FileName); err != nil {
		return err
	}
	dirRoot, err := pathsafe.OpenRoot(rootDir)
	if err != nil {
		return err
	}
	defer dirRoot.Close()
	data, err := marshal(r)
	if err != nil {
		return err
	}
	if err := dirRoot.MkdirAll(".github/carl", 0755); err != nil {
		return err
	}
	f, err := dirRoot.OpenFile(FileName, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		_ = dirRoot.Remove(FileName)
		return err
	}
	if err := f.Close(); err != nil {
		_ = dirRoot.Remove(FileName)
		return err
	}
	return nil
}

func marshal(r *Runtime) ([]byte, error) {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// Exists reports whether the runtime manifest exists at rootDir/FileName.
func Exists(rootDir string) bool {
	_, err := os.Stat(filepath.Join(rootDir, FileName))
	return !errors.Is(err, os.ErrNotExist)
}
