package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
)

// the parsed files of one go package, in one place. every file must claim the same
// package name; Validate is where that gets checked.
type Package struct {
	Name  string
	Files []*ParsedFile
	fset  *token.FileSet
}

// name may be empty, in which case the first file added decides.
func NewPackage(name string) *Package {
	return &Package{
		Name: strings.TrimSpace(name),
	}
}

// nil files are ignored. the first file also donates its fileset, because
// position lookups need the set the file was parsed with.
func (p *Package) Add(file *ParsedFile) {
	if file == nil || file.File == nil {
		return
	}

	if p.Name == "" {
		p.Name = file.PackageName()
	}

	if p.fset == nil {
		p.fset = file.Fset
	}

	p.Files = append(p.Files, file)
}

// Add in a loop. no validation until you ask for it.
func (p *Package) AddFiles(files ...*ParsedFile) {
	for _, file := range files {
		p.Add(file)
	}
}

// for callers that parsed everything into one shared set up front.
func (p *Package) SetFileSet(fset *token.FileSet) {
	if p == nil {
		return
	}

	p.fset = fset
}

// file count. Empty is the same question asked the other way round.
func (p *Package) Len() int {
	return len(p.Files)
}

func (p *Package) Empty() bool {
	return len(p.Files) == 0
}

// path order, stable. makes output independent of directory listing order.
func (p *Package) Sort() {
	sort.SliceStable(p.Files, func(i, j int) bool {
		return p.Files[i].Path < p.Files[j].Path
	})
}

// checks what the type checker would otherwise fail on in a confusing way: no
// files, no name, a file from another package, the same path twice. paths
// compare after Clean, and "." (an in-memory file) is exempt from the duplicate check.
func (p *Package) Validate() error {
	if p == nil {
		return fmt.Errorf("compiler: nil package")
	}

	if len(p.Files) == 0 {
		return fmt.Errorf("compiler: empty package")
	}

	if strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("compiler: package has no name")
	}

	seen := make(map[string]struct{}, len(p.Files))

	for _, file := range p.Files {
		if file == nil || !file.Valid() {
			return fmt.Errorf("compiler: package contains invalid file")
		}

		if file.PackageName() != p.Name {
			return fmt.Errorf(
				"compiler: file %q belongs to package %q, expected %q",
				file.Path,
				file.PackageName(),
				p.Name,
			)
		}

		path := filepath.Clean(file.Path)
		if path != "." {
			if _, exists := seen[path]; exists {
				return fmt.Errorf("compiler: duplicate package file %q", path)
			}
			seen[path] = struct{}{}
		}
	}

	return nil
}

// cleaned paths of the files, skipping any without one.
func (p *Package) Paths() []string {
	result := make([]string, 0, len(p.Files))
	for _, file := range p.Files {
		if file == nil || file.Path == "" {
			continue
		}
		result = append(result, filepath.Clean(file.Path))
	}
	return result
}

// total top level declarations across files. a rough size measure.
func (p *Package) Declarations() int {
	count := 0
	for _, file := range p.Files {
		if file == nil || file.File == nil {
			continue
		}
		count += len(file.File.Decls)
	}
	return count
}

// funcs and methods together, in file order.
func (p *Package) Functions() []*ast.FuncDecl {
	var result []*ast.FuncDecl

	for _, file := range p.Files {
		if file == nil || file.File == nil {
			continue
		}

		for _, decl := range file.File.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok {
				result = append(result, fn)
			}
		}
	}

	return result
}

// every `type` spec, including the ones inside grouped declarations.
func (p *Package) Types() []*ast.TypeSpec {
	var result []*ast.TypeSpec

	for _, file := range p.Files {
		if file == nil || file.File == nil {
			continue
		}

		for _, decl := range file.File.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}

			for _, spec := range gen.Specs {
				if typeSpec, ok := spec.(*ast.TypeSpec); ok {
					result = append(result, typeSpec)
				}
			}
		}
	}

	return result
}

// unique import paths, sorted. aliases and blank imports are not told apart.
func (p *Package) Imports() []string {
	seen := make(map[string]struct{})
	var result []string

	for _, file := range p.Files {
		if file == nil || file.File == nil {
			continue
		}

		for _, spec := range file.File.Imports {
			if spec.Path == nil {
				continue
			}

			path := strings.Trim(spec.Path.Value, `"`)
			if path == "" {
				continue
			}

			if _, exists := seen[path]; exists {
				continue
			}

			seen[path] = struct{}{}
			result = append(result, path)
		}
	}

	sort.Strings(result)
	return result
}

// true for package main with a plain func main (a method called main does not count).
func (p *Package) HasMain() bool {
	if p.Name != "main" {
		return false
	}

	for _, fn := range p.Functions() {
		if fn.Name != nil && fn.Name.Name == "main" && fn.Recv == nil {
			return true
		}
	}

	return false
}

// prefers the package's own set; if none was set it borrows a file's, and as a
// last resort returns an empty one so callers never get nil.
func (p *Package) FileSet() *token.FileSet {
	if p != nil && p.fset != nil {
		return p.fset
	}

	for _, file := range p.Files {
		if file != nil && file.Fset != nil {
			return file.Fset
		}
	}

	return token.NewFileSet()
}

// bare ast files, in the form go/types.Config.Check wants.
func (p *Package) ASTFiles() []*ast.File {
	result := make([]*ast.File, 0, len(p.Files))

	for _, file := range p.Files {
		if file == nil || file.File == nil {
			continue
		}

		result = append(result, file.File)
	}

	return result
}

// pos -> file:line:col through the package's fileset.
func (p *Package) Position(pos token.Pos) token.Position {
	return p.FileSet().Position(pos)
}
