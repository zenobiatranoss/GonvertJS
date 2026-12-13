package compiler

import (
	"fmt"
	"go/ast"
	goparser "go/parser"
	gotoken "go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/zenobiatranoss/GonvertJS/backend/javascript"
	"github.com/zenobiatranoss/GonvertJS/types"
)

type Compiler struct {
	Options Options
}

func New(options Options) (*Compiler, error) {
	options = options.Normalize()
	if err := options.Validate(); err != nil {
		return nil, err
	}
	return &Compiler{Options: options}, nil
}

func NewDefault() *Compiler {
	return &Compiler{Options: DefaultOptions()}
}

func (c *Compiler) CompileFile(path string) (string, error) {
	if c == nil {
		return "", fmt.Errorf("nil compiler")
	}
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("empty source path")
	}

	// a file that imports a package built from go's source is compiled in a
	// module made for it, the same as the source form does.
	if data, readErr := os.ReadFile(path); readErr == nil && importsSourceBuiltStdlib(string(data)) {
		if code, ok, err := c.compileInTemporaryModule(filepath.Base(path), string(data)); ok {
			return code, err
		}
	}

	// The comments of a file are read as well as its declarations, since what a
	// declaration asks of the JavaScript it is written as is written in the
	// comment above it.
	parsed, err := ParseFileWithOptions(path, ParseOptions{ParseComments: true})
	if err != nil {
		return "", err
	}

	return c.compileParsed(parsed)
}

// compileParsed writes a file that has already been read out as the JavaScript
// program it stands for. It is the half of compiling that does not read the file
// from disk, so the same work is done whether the source came from a path or
// from a string.
func (c *Compiler) compileParsed(parsed *ParsedFile) (string, error) {
	analysis, err := Analyze(parsed)
	if err != nil {
		return "", err
	}

	// A file compiled on its own still answers //go:embed, which is read from
	// the directory the file is in, the way Go reads it.
	embeds, err := collectFileEmbeds(filepath.Dir(parsed.Path), []*ast.File{parsed.File})
	if err != nil {
		return "", err
	}
	javascript.RegisterEmbeds(embeds)
	defer javascript.ForgetEmbeds(embeds)

	exports := ExportedDeclarations([]*ParsedFile{parsed}, analysis.Types)

	output, err := javascript.EmitWithContextOptionsTarget(
		parsed.File,
		analysis.Types,
		analysis.Semantic,
		c.Options.Runtime,
		c.Options.Target,
		Handlers(exports)...,
	)
	if err != nil {
		return "", err
	}

	var sources []javascript.SourceMapSource
	if c.Options.SourceMap {
		sources = []javascript.SourceMapSource{{
			Name:    filepath.Base(parsed.Path),
			Content: string(parsed.Source),
		}}
	}

	pkg := NewPackage(parsed.File.Name.Name)
	pkg.Add(parsed)

	return c.wrapExportsWithSources(runInitFunctions(pkg, runDeferredInits(output)), sources, exports), nil
}

// runInitFunctions makes the init functions of a program run before main, in
// the order they are declared, each under a name of its own since a program may
// declare any number of them and a function name can be declared only once.
func runInitFunctions(pkg *Package, code string) string {
	if !strings.Contains(code, "return yield* main();") {
		return code
	}

	code, calls := renameInitFunctions(pkg, code)

	if calls == "" {
		return code
	}

	return strings.Replace(code, "return yield* main();", calls+"return yield* main();", 1)
}

// runDeferredInits makes the assignments that were held back while a package
// level variable was written. Go makes them once every declaration in the
// package is in place, which is before the init functions of the package run and
// before main is called, so the call is placed ahead of both.
func runDeferredInits(code string) string {
	if !strings.Contains(code, "go2jsDeferInit(") {
		return code
	}

	return strings.Replace(code, "return yield* main();", "go2jsRunInitializers();\nreturn yield* main();", 1)
}

func (c *Compiler) CompilePackage(pkg *Package) (string, error) {
	if c == nil {
		return "", fmt.Errorf("nil compiler")
	}
	if pkg == nil {
		return "", fmt.Errorf("nil package")
	}

	analysis, err := AnalyzePackage(pkg)
	if err != nil {
		return "", err
	}

	var parts []string
	needsRuntime := false
	packagePath := ""

	exports := ExportedDeclarations(pkg.Files, analysis.Types)

	var blockingFiles []*ast.File

	for _, parsed := range pkg.Files {
		if parsed != nil && parsed.File != nil {
			blockingFiles = append(blockingFiles, parsed.File)
		}
	}

	javascript.PrepareBlocking(blockingFiles, analysis.Types, analysis.Semantic, c.Options.Target, packagePathOf(analysis.Types), nil)

	for _, parsed := range pkg.Files {
		if parsed == nil || parsed.File == nil {
			return "", fmt.Errorf("package contains invalid file")
		}

		// The path of the package is told to the emitter so that a type declared in
		// another file of it is known to be one of this package, which a file
		// only knows about its own declarations.
		if packagePath == "" {
			packagePath = packagePathOf(analysis.Types)
		}

		// The runtime is written once for the package rather than once for each
		// file of it, so the files are emitted without it and it is put in front
		// of the whole package if any of them asks for it. What the package hands
		// over is handed over from the file each declaration was written in, which
		// is where the declaration it hands over is.
		code, needs, err := javascript.EmitFile(
			parsed.File,
			analysis.Types,
			analysis.Semantic,
			false,
			c.Options.Target,
			packagePath,
			nil,
			Handlers(fileExportsOf(parsed, analysis.Types))...,
		)
		if err != nil {
			return "", err
		}

		if needs {
			needsRuntime = true
		}

		parts = append(parts, code)
	}

	code := strings.Join(parts, "\n")

	if c.Options.Runtime && needsRuntime {
		code = javascript.ProgramRuntime(code, c.Options.Target) + code
	}

	var sources []javascript.SourceMapSource
	if c.Options.SourceMap {
		sources = packageSourceMapSources(pkg)
	}

	return c.wrapExportsWithSources(runInitFunctions(pkg, runDeferredInits(code)), sources, exports), nil
}

func (c *Compiler) CompileDirectory(dir string) (string, error) {
	if c == nil {
		return "", fmt.Errorf("nil compiler")
	}

	dir = strings.TrimSpace(dir)
	if dir == "" {
		return "", fmt.Errorf("empty source directory")
	}

	// A project is written out as the module it is written for, with what it was
	// asked to hand over handed over, so it is not wrapped again here.
	if _, _, err := findModuleRoot(dir); err == nil {
		return compileProjectWithOptions(dir, c.Options)
	}

	pkg, err := ParsePackageDirWithOptions(dir, ParseOptions{ParseComments: true})
	if err != nil {
		return "", err
	}

	return c.CompilePackage(pkg)
}

func (c *Compiler) CompileSource(source string) (string, error) {
	return c.CompileSourceFile("main.go", source)
}

func (c *Compiler) CompileSourceFile(filename, source string) (string, error) {
	if c == nil {
		return "", fmt.Errorf("nil compiler")
	}

	if strings.TrimSpace(filename) == "" {
		filename = "main.go"
	}

	filename = filepath.Base(filename)
	if filepath.Ext(filename) != ".go" {
		return "", fmt.Errorf("source filename must have .go extension")
	}

	// A program that imports a package go's own source builds needs the module
	// that build runs in, so it is given one for the length of the compile. Where
	// there is no filesystem to make it in, the program is compiled as it is and
	// the import says why it cannot be.
	if importsSourceBuiltStdlib(source) {
		if code, ok, err := c.compileInTemporaryModule(filename, source); ok {
			return code, err
		}
	}

	// The source is read from the string rather than written to a file and read
	// back, so a program is compiled the same way wherever the compiler runs,
	// including where there is no filesystem to write a file to.
	parsed, err := ParseSourceWithOptions(filename, []byte(source), ParseOptions{ParseComments: true})
	if err != nil {
		return "", err
	}

	return c.compileParsed(parsed)
}

func (c *Compiler) CompileProject(dir string) (string, error) {
	if c == nil {
		return "", fmt.Errorf("nil compiler")
	}

	dir = strings.TrimSpace(dir)
	if dir == "" {
		return "", fmt.Errorf("empty project directory")
	}

	if _, _, err := findModuleRoot(dir); err != nil {
		return "", err
	}

	// A project is written out as the module it is written for, with what it was
	// asked to hand over handed over, so it is not wrapped again here.
	return CompileProjectWithOptions(dir, c.Options)
}

// wrapExportsWithSources writes a program out as the module it is written for,
// with what it exports handed over at the end of it, and with the source it was
// written from beside it when a source map was asked for.
//
// The exports go inside the module rather than after it, since where a module
// names what it exports is inside the module, and a program written as an
// expression hands nothing over because an expression has nowhere to hand
// anything to.
func (c *Compiler) wrapExportsWithSources(source string, sources []javascript.SourceMapSource, exports []Export) string {
	output := wrapExports(source, c.Options, exports)

	if c.Options.SourceMap {
		output = javascript.AppendInlineSourceMap(output, sources)
	}

	return output
}

// wrapExports writes a program out as the module it is written for, with what it
// exports handed over at the end of it.
func wrapExports(source string, options Options, exports []Export) string {
	if options.StackMegabytes > 0 {
		source = strings.Replace(source, "try { go2jsRunMain(", fmt.Sprintf("go2jsStackMegabytes = %d;\ntry { go2jsRunMain(", options.StackMegabytes), 1)
	}

	module := javascript.ModuleOptions{
		Format: javascript.ModuleFormat(options.Module),
		Strict: options.Strict,
	}

	source += ExportHandlers(exports, module.Format)

	output := javascript.WrapModule(source, module)

	if options.Strict && !strings.Contains(output, `"use strict";`) {
		output = `"use strict";` + "\n" + output
	}

	return javascript.FormatJavaScript(output, options.Minify)
}

func packageSourceMapSources(pkg *Package) []javascript.SourceMapSource {
	if pkg == nil {
		return nil
	}

	fset := pkg.FileSet()
	sources := make([]javascript.SourceMapSource, 0, len(pkg.Files))
	seen := make(map[string]bool)

	for _, parsed := range pkg.Files {
		if parsed == nil || parsed.File == nil {
			continue
		}

		filename := fset.Position(parsed.File.Pos()).Filename
		if filename == "" || seen[filename] {
			continue
		}

		data, err := os.ReadFile(filename)
		if err != nil {
			continue
		}

		seen[filename] = true
		sources = append(sources, javascript.SourceMapSource{
			Name:    filepath.Base(filename),
			Content: string(data),
		})
	}

	return sources
}

// packagePathOf is the path the go tool knows the package a file belongs to by,
// which is what tells a declaration of this package apart from one of a package
// beside it. A file compiled on its own carries the path of a whole program
// rather than of a package, and there is nothing to tell apart there, so the
// emitter is told nothing in that case.
func packagePathOf(analysis *types.Result) string {

	if analysis == nil || analysis.Package == nil {
		return ""
	}

	path := analysis.Package.Path()
	if path == "" || path == "command-line-arguments" {
		return ""
	}

	return path
}

// importsSourceBuiltStdlib says whether a program imports a package of go's
// standard library that is built from go's source.
func importsSourceBuiltStdlib(source string) bool {
	file, err := goparser.ParseFile(gotoken.NewFileSet(), "main.go", source, goparser.ImportsOnly)
	if err != nil || file == nil {
		return false
	}

	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err == nil && javascript.IsSourceBuiltStdlib(path) {
			return true
		}
	}

	return false
}

// compileInTemporaryModule writes the program out as a module of its own and
// compiles that. ok says whether a module could be made at all.
func (c *Compiler) compileInTemporaryModule(filename, source string) (string, bool, error) {
	dir, err := os.MkdirTemp("", "go2js-module-")
	if err != nil {
		return "", false, nil
	}

	defer os.RemoveAll(dir)

	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module program\n\ngo 1.24\n"), 0o644); err != nil {
		return "", false, nil
	}

	if err := os.WriteFile(filepath.Join(dir, filename), []byte(source), 0o644); err != nil {
		return "", false, nil
	}

	code, err := compileProjectWithOptions(dir, c.Options)

	return code, true, err
}
