package mdfm

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Document represents a markdown file and its parsed frontmatter.
type Document struct {
	Path        string                 `json:"path"`
	Frontmatter map[string]any         `json:"frontmatter"`
}

// ScanOptions controls how directory scanning operates.
type ScanOptions struct {
	Extensions     []string // file extensions to include (with dot), default: .md,.markdown,.mdx
	IncludeHidden  bool     // include dotfiles and dot-directories
	SkipDirs       []string // directory basenames to skip entirely
	FollowSymlinks bool     // follow symlinked files (symlinked directories are always skipped)
}

// DefaultExtensions returns the default markdown extensions.
func DefaultExtensions() []string {
	return []string{".md", ".markdown", ".mdx"}
}

// DefaultSkipDirs are common large/unwanted directories.
func DefaultSkipDirs() []string {
	return []string{".git", "node_modules", "vendor", ".cache"}
}

// Scan walks root recursively and returns Documents for files with supported extensions.
// It parses YAML (---) or TOML (+++) frontmatter at the beginning of files.
func Scan(ctx context.Context, root string, opts ScanOptions) ([]*Document, error) {
	if root == "" {
		root = "."
	}
	if len(opts.Extensions) == 0 {
		opts.Extensions = DefaultExtensions()
	}
	if len(opts.SkipDirs) == 0 {
		opts.SkipDirs = DefaultSkipDirs()
	}
	extSet := make(map[string]struct{}, len(opts.Extensions))
	for _, e := range opts.Extensions {
		e = strings.ToLower(strings.TrimSpace(e))
		if e == "" { continue }
		if !strings.HasPrefix(e, ".") { e = "." + e }
		extSet[e] = struct{}{}
	}

	skipSet := make(map[string]struct{}, len(opts.SkipDirs))
	for _, d := range opts.SkipDirs {
		d = strings.TrimSpace(d)
		if d != "" { skipSet[d] = struct{}{} }
	}

	var docs []*Document
	walkFn := func(path string, d fs.DirEntry, err error) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if err != nil {
			// Return error for the caller to handle, but keep walking by default
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if !opts.IncludeHidden && strings.HasPrefix(name, ".") {
				return fs.SkipDir
			}
			if _, ok := skipSet[name]; ok {
				return fs.SkipDir
			}
			// Do not follow symlinked directories
			if d.Type()&fs.ModeSymlink != 0 {
				return fs.SkipDir
			}
			return nil
		}

		// Regular file or symlinked file
		ext := strings.ToLower(filepath.Ext(name))
		if _, ok := extSet[ext]; !ok {
			return nil
		}
		if !opts.IncludeHidden && strings.HasPrefix(name, ".") {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			if !opts.FollowSymlinks {
				return nil
			}
			// Ensure target exists (best-effort)
			if _, err := os.Stat(path); err != nil {
				return nil
			}
		}

		fm, err := ParseFrontmatterFile(path)
		if err != nil {
			// Non-fatal: collect errors? For simplicity, ignore files with bad frontmatter
			return nil
		}
		docs = append(docs, &Document{Path: path, Frontmatter: fm})
		return nil
	}

	err := filepath.WalkDir(root, walkFn)
	if err != nil && !errors.Is(err, context.Canceled) {
		return docs, err
	}
	return docs, nil
}
