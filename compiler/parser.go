package compiler

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// a parsed go file plus the things you keep needing afterwards: its fileset for
// positions and the original bytes for error excerpts.
type ParsedFile struct {
	File   *ast.File
	Fset   *token.FileSet
	Path   string
	Source []byte
}

// knobs for go/parser. all off by default, which is the fast path.
type ParseOptions struct {
	Trace                bool
	ParseComments        bool
	SkipObjectResolution bool
}

// AllErrors always: reporting ten mistakes at once beats making someone fix
// them one build at a time.
func parserMode(options ParseOptions) parser.Mode {
	mode := parser.AllErrors

	if options.ParseComments {
		mode |= parser.ParseComments
	}

	if options.SkipObjectResolution {
		mode |= parser.SkipObjectResolution
	}

	return mode
}

// reads and parses a file from disk with default options.
func ParseFile(filename string) (*ParsedFile, error) {
	return ParseFileWithOptions(filename, ParseOptions{})
}

func ParseFileWithOptions(filename string, options ParseOptions) (*ParsedFile, error) {
	fset := token.NewFileSet()
	return ParseFileWithFileSet(fset, filename, options)
}

// use this when several files must share one fileset (they must, for a package).
// the file is read twice, once by the parser and once for Source, which is
// wasteful but keeps the parser's own error positions intact.
func ParseFileWithFileSet(fset *token.FileSet, filename string, options ParseOptions) (*ParsedFile, error) {
	if fset == nil {
		return nil, fmt.Errorf("compiler: nil file set")
	}

	file, err := parser.ParseFile(fset, filename, nil, parserMode(options))
	if err != nil {
		return nil, err
	}

	source, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	return &ParsedFile{
		File:   file,
		Fset:   fset,
		Path:   filename,
		Source: source,
	}, nil
}

// same as ParseFile but from memory. filename only labels positions.
func ParseSource(filename string, source []byte) (*ParsedFile, error) {
	return ParseSourceWithOptions(filename, source, ParseOptions{})
}

func ParseSourceWithOptions(filename string, source []byte, options ParseOptions) (*ParsedFile, error) {
	fset := token.NewFileSet()
	return ParseSourceWithFileSet(fset, filename, source, options)
}

// Source is a copy, so the caller can reuse or modify its buffer afterwards.
func ParseSourceWithFileSet(fset *token.FileSet, filename string, source []byte, options ParseOptions) (*ParsedFile, error) {
	if fset == nil {
		return nil, fmt.Errorf("compiler: nil file set")
	}

	file, err := parser.ParseFile(fset, filename, source, parserMode(options))
	if err != nil {
		return nil, err
	}

	return &ParsedFile{
		File:   file,
		Fset:   fset,
		Path:   filename,
		Source: append([]byte(nil), source...),
	}, nil
}

// parses a list of files as one package.
func ParsePackage(filenames []string) (*Package, error) {
	return ParsePackageWithOptions(filenames, ParseOptions{})
}

// files are parsed in sorted order so errors come out the same on every run.
// mixed package names are rejected here, before the type checker sees them.
func ParsePackageWithOptions(filenames []string, options ParseOptions) (*Package, error) {
	if len(filenames) == 0 {
		return nil, fmt.Errorf("compiler: no package files")
	}

	paths := append([]string(nil), filenames...)
	sort.Strings(paths)

	fset := token.NewFileSet()
	pkg := NewPackage("")

	for _, filename := range paths {
		parsed, err := ParseFileWithFileSet(fset, filename, options)
		if err != nil {
			return nil, err
		}

		if pkg.Name == "" {
			pkg.Name = parsed.PackageName()
		}

		if parsed.PackageName() != pkg.Name {
			return nil, fmt.Errorf(
				"compiler: package name mismatch: %s declares %q, expected %q",
				filename,
				parsed.PackageName(),
				pkg.Name,
			)
		}

		pkg.Add(parsed)
	}

	pkg.SetFileSet(fset)
	pkg.Sort()

	return pkg, nil
}

// build constraints are evaluated as if we were targeting js/wasm: that is the
// platform the generated code pretends to be on.
const (
	go2jsGOOS   = "js"
	go2jsGOARCH = "wasm"
)

// asks go/build whether a file name and its //go:build lines fit js/wasm.
// errors count as "no" so a broken constraint never pulls a file in.
func buildFileMatches(dir, path string) bool {
	ctx := build.Default
	ctx.GOOS = go2jsGOOS
	ctx.GOARCH = go2jsGOARCH

	should, err := ctx.MatchFile(dir, path)
	if err != nil {
		return false
	}

	return should
}

// parses every buildable .go file in a directory.
func ParsePackageDir(dirname string) (*Package, error) {
	return ParsePackageDirWithOptions(dirname, ParseOptions{})
}

// skips subdirectories, _test files and anything the js/wasm constraints rule
// out. a directory with nothing left is an error, not an empty package.
func ParsePackageDirWithOptions(dirname string, options ParseOptions) (*Package, error) {
	entries, err := os.ReadDir(dirname)
	if err != nil {
		return nil, err
	}

	files := make([]string, 0, len(entries))

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		if !strings.HasSuffix(name, ".go") {
			continue
		}

		if strings.HasSuffix(name, "_test.go") {
			continue
		}

		full := filepath.Join(dirname, name)

		if !buildFileMatches(dirname, name) {
			continue
		}

		files = append(files, full)
	}

	sort.Strings(files)

	if len(files) == 0 {
		return nil, fmt.Errorf("compiler: no Go source files in %s", dirname)
	}

	return ParsePackageWithOptions(files, options)
}

// a nil file or a missing fileset gives the zero position, not a panic.
func (p *ParsedFile) Position(pos token.Pos) token.Position {
	if p == nil || p.Fset == nil {
		return token.Position{}
	}

	return p.Fset.Position(pos)
}

// byte offset of a position, ignoring //line directives. -1 when unknown.
func (p *ParsedFile) Offset(pos token.Pos) int {
	if p == nil || p.Fset == nil {
		return -1
	}

	position := p.Fset.PositionFor(pos, false)
	return position.Offset
}

// has both an ast and a fileset, the minimum for doing anything useful.
func (p *ParsedFile) Valid() bool {
	return p != nil && p.File != nil && p.Fset != nil
}

// the name in the package clause, or empty for an invalid file.
func (p *ParsedFile) PackageName() string {
	if !p.Valid() || p.File.Name == nil {
		return ""
	}

	return p.File.Name.Name
}

// import specs as the parser saw them.
func (p *ParsedFile) Imports() []*ast.ImportSpec {
	if !p.Valid() {
		return nil
	}

	return p.File.Imports
}

// top level decls in source order.
func (p *ParsedFile) Declarations() []ast.Decl {
	if !p.Valid() {
		return nil
	}

	return p.File.Decls
}
