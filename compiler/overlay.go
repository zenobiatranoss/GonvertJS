package compiler

import (
	"embed"
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

// overlaySources holds go source that is built in place of a package of go's
// own that cannot be built from its real source, because the real one reads
// state the runtime keeps (internal/godebug) or is stood in front of a
// hardware-backed implementation. each one has the same exported names as the
// package it stands for.
//
//go:embed overlay
var overlaySources embed.FS

// overlayDir writes the stand-in for a package out and says where it is. the
// parser reads a directory, so the stand-in has to be one.
func (p *project) overlayDir(importPath string) (string, bool) {
	source := path.Join("overlay", importPath)
	entries, err := fs.ReadDir(overlaySources, source)
	if err != nil || len(entries) == 0 {
		return "", false
	}

	if p.overlayRoot == "" {
		// one folder every compile shares, so nothing is left behind per run
		p.overlayRoot = filepath.Join(os.TempDir(), "go2js-overlay")
	}

	dir := filepath.Join(p.overlayRoot, filepath.FromSlash(importPath))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", false
	}

	for _, entry := range entries {
		data, err := overlaySources.ReadFile(path.Join(source, entry.Name()))
		if err != nil {
			return "", false
		}
		target := filepath.Join(dir, entry.Name())
		if have, err := os.ReadFile(target); err == nil && string(have) == string(data) {
			continue
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return "", false
		}
	}

	return dir, true
}
