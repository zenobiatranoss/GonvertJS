package compiler

import (
	"fmt"
	"go/ast"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/zenobiatranoss/GonvertJS/backend/javascript"
)

// embedDirective is what a //go:embed comment above a variable asks for: the
// patterns that name the files, and the files themselves once they are read.
// The directive is answered at build time because the program is a bundle of
// JavaScript, where the filesystem of the build machine is not there to read.
func collectEmbeds(dir string, pkg *Package) (map[*ast.ValueSpec][]javascript.EmbedFile, error) {
	if pkg == nil {
		return map[*ast.ValueSpec][]javascript.EmbedFile{}, nil
	}

	files := make([]*ast.File, 0, len(pkg.Files))

	for _, file := range pkg.Files {
		if file == nil || file.File == nil {
			continue
		}

		files = append(files, file.File)
	}

	return collectFileEmbeds(dir, files)
}

func collectFileEmbeds(dir string, files []*ast.File) (map[*ast.ValueSpec][]javascript.EmbedFile, error) {
	embeds := map[*ast.ValueSpec][]javascript.EmbedFile{}

	for _, file := range files {
		if file == nil {
			continue
		}

		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)

			if !ok {
				continue
			}

			for _, spec := range gen.Specs {
				valueSpec, ok := spec.(*ast.ValueSpec)

				if !ok {
					continue
				}

				groups := []*ast.CommentGroup{valueSpec.Doc}

				if len(gen.Specs) == 1 {
					groups = append(groups, gen.Doc)
				}

				patterns, found := embedPatterns(groups)

				if !found {
					continue
				}

				kind, err := embedKind(valueSpec)

				if err != nil {
					return nil, err
				}

				if kind == "fs" {
					return nil, fmt.Errorf("compiler: //go:embed %s: embed.FS is not available in the JavaScript runtime; embed a string or a []byte instead", embedName(valueSpec))
				}

				files, err := readEmbedFiles(dir, patterns)

				if err != nil {
					return nil, err
				}

				if kind != "fs" && len(files) != 1 {
					return nil, fmt.Errorf("compiler: //go:embed %s: a string or []byte needs exactly one file, and %d matched", embedName(valueSpec), len(files))
				}

				embeds[valueSpec] = files
			}
		}
	}

	return embeds, nil
}

func embedName(spec *ast.ValueSpec) string {
	if spec == nil || len(spec.Names) == 0 {
		return "variable"
	}

	return spec.Names[0].Name
}

// embedPatterns reads the patterns of a directive in the comment groups above
// a declaration. A directive may carry further patterns on the lines below it,
// which is how Go writes a list too long for one line.
func embedPatterns(groups []*ast.CommentGroup) ([]string, bool) {
	var patterns []string
	found := false
	continuing := false

	for _, group := range groups {
		if group == nil {
			continue
		}

		for _, comment := range group.List {
			text := strings.TrimSpace(strings.TrimPrefix(comment.Text, "//"))

			if strings.HasPrefix(text, "go:embed") {
				found = true
				continuing = true

				for _, field := range strings.Fields(strings.TrimSpace(strings.TrimPrefix(text, "go:embed"))) {
					patterns = append(patterns, field)
				}

				continue
			}

			if continuing && text != "" && !strings.HasPrefix(text, "go:") {
				for _, field := range strings.Fields(text) {
					patterns = append(patterns, field)
				}

				continue
			}

			continuing = false
		}
	}

	return patterns, found
}

// embedKind reports what a declared variable can hold. A string and a []byte
// are the two the compiler can write out whole; an embed.FS needs a filesystem
// to answer for, which is refused with an explanation rather than left empty.
func embedKind(spec *ast.ValueSpec) (string, error) {
	if spec.Type == nil {
		return "", fmt.Errorf("compiler: //go:embed %s needs an explicit string or []byte type", embedName(spec))
	}

	switch t := spec.Type.(type) {
	case *ast.Ident:
		if t.Name == "string" {
			return "string", nil
		}
	case *ast.ArrayType:
		if t.Len == nil {
			if elt, ok := t.Elt.(*ast.Ident); ok && elt.Name == "byte" {
				return "bytes", nil
			}
		}
	case *ast.SelectorExpr:
		if pkg, ok := t.X.(*ast.Ident); ok && pkg.Name == "embed" && t.Sel.Name == "FS" {
			return "fs", nil
		}
	}

	return "", fmt.Errorf("compiler: //go:embed %s supports a string or a []byte, not %T", embedName(spec), spec.Type)
}

// readEmbedFiles expands the patterns the way the Go tool does for the parts
// that matter here: a path is relative to the package directory, a wildcard
// names the files it matches, and names beginning with a dot or an underscore
// are left out of a wildcard match.
func readEmbedFiles(dir string, patterns []string) ([]javascript.EmbedFile, error) {
	seen := map[string]bool{}
	var files []javascript.EmbedFile

	for _, pattern := range patterns {
		pattern = strings.TrimPrefix(pattern, "all:")

		if pattern == "" {
			return nil, fmt.Errorf("compiler: //go:embed names an empty path")
		}

		if path.IsAbs(pattern) || pattern == ".." || strings.HasPrefix(pattern, "../") {
			return nil, fmt.Errorf("compiler: //go:embed %q is outside the package directory", pattern)
		}

		matches, err := filepath.Glob(filepath.Join(dir, filepath.FromSlash(pattern)))

		if err != nil {
			return nil, fmt.Errorf("compiler: //go:embed %q: %v", pattern, err)
		}

		if len(matches) == 0 {
			return nil, fmt.Errorf("compiler: //go:embed %q matches no files", pattern)
		}

		sort.Strings(matches)

		for _, match := range matches {
			info, err := os.Stat(match)

			if err != nil {
				return nil, err
			}

			if info.IsDir() {
				continue
			}

			name, err := filepath.Rel(dir, match)

			if err != nil {
				return nil, err
			}

			name = filepath.ToSlash(name)

			if seen[name] {
				continue
			}

			// A wildcard does not name a file whose own name begins with a
			// dot or an underscore, the same limit the Go tool puts on it.
			if base := path.Base(name); strings.Contains(pattern, "*") && (strings.HasPrefix(base, ".") || strings.HasPrefix(base, "_")) {
				continue
			}

			data, err := os.ReadFile(match)

			if err != nil {
				return nil, err
			}

			seen[name] = true
			files = append(files, javascript.EmbedFile{Name: name, Data: data})
		}
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("compiler: //go:embed matched no files")
	}

	return files, nil
}
