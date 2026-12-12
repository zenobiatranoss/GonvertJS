package javascript

import (
	"fmt"
	"go/ast"
	gotypesstd "go/types"
	"path/filepath"
	"sort"
	"strings"
)

var supportedStdlibPackages = func() map[string]map[string]bool {
	_ = stdlibFuncMapsInitialized

	supported := make(map[string]map[string]bool, len(stdlibFuncMaps))

	for name, functions := range stdlibFuncMaps {
		supported[name] = funcSet(functions)
	}

	supported["fmt"] = funcSet(fmtFuncs)
	supported["errors"] = funcSet(errorsFuncs)
	supported["encoding"] = funcSet(encodingFuncs)

	contextSymbols := funcSet(contextFuncs)
	for name := range contextFunctions {
		contextSymbols[name] = true
	}
	for name := range map[string]string{
		"Background":       "go2jsContextBackground",
		"TODO":             "go2jsContextBackground",
		"WithCancel":       "go2jsContextWithCancel",
		"WithValue":        "go2jsContextWithValue",
		"WithTimeout":      "go2jsContextWithTimeout",
		"WithDeadline":     "go2jsContextWithDeadline",
		"AfterFunc":        "go2jsContextAfterFunc",
		"Cause":            "go2jsContextCause",
		"Canceled":         "go2jsContextCanceled",
		"DeadlineExceeded": "go2jsContextDeadlineExceeded",
	} {
		contextSymbols[name] = true
	}
	supported["context"] = contextSymbols

	for path, aliases := range stdlibPkgAliases {
		for _, alias := range aliases {
			supported[alias] = supported[path]
		}
	}

	return supported
}()

func funcSet(entries map[string]string) map[string]bool {
	set := make(map[string]bool, len(entries))

	for name := range entries {
		set[name] = true
	}

	return set
}

func (e *emitter) packageSelectorName(selector *ast.SelectorExpr) (string, string, bool) {
	if !e.isPackageSelector(selector) {
		return "", "", false
	}

	pkg, ok := selector.X.(*ast.Ident)
	if !ok {
		return "", "", false
	}

	if e.analysis == nil || e.analysis.Uses == nil {
		return "", "", false
	}

	if _, ok := e.analysis.Uses[pkg].(*gotypesstd.PkgName); !ok {
		return "", "", false
	}

	return pkg.Name, selector.Sel.Name, true
}

func (e *emitter) positionOf(node ast.Node) string {
	if e.semantic == nil || node == nil {
		return ""
	}

	position := e.semantic.Position(node.Pos())

	// A line directive that gives a relative filename is resolved against the
	// source file directory by go/token. Strip that prefix so the name reported
	// to the runtime matches the name written in the directive.
	if e.semantic.FileSet != nil && position.Filename != "" {
		unadjusted := e.semantic.FileSet.PositionFor(node.Pos(), false)
		if unadjusted.Filename != "" {
			dir := filepath.Dir(unadjusted.Filename)
			prefix := dir + string(filepath.Separator)
			if strings.HasPrefix(position.Filename, prefix) {
				position.Filename = strings.TrimPrefix(position.Filename, prefix)
			}
		}
	}

	// A line directive that names no file leaves the filename empty, which the
	// compiler writes as ?? and the test asks for. The position still names a
	// line, so it is kept.
	if position.Filename == "" {
		position.Filename = "??"
	}

	return position.String()
}

func (e *emitter) unsupportedStdlibError(position string, format string, args ...interface{}) error {
	message := fmt.Sprintf(format, args...)

	if position == "" {
		return fmt.Errorf("%s", message)
	}

	return fmt.Errorf("%s: %s", position, message)
}

// packageImportPath reports the import path a package selector refers to.
func (e *emitter) packageImportPath(selector *ast.SelectorExpr) (string, bool) {
	if !e.isPackageSelector(selector) {
		return "", false
	}

	pkg, ok := selector.X.(*ast.Ident)
	if !ok {
		return "", false
	}

	if e.analysis == nil || e.analysis.Uses == nil {
		return "", false
	}

	name, ok := e.analysis.Uses[pkg].(*gotypesstd.PkgName)
	if !ok {
		return "", false
	}

	return name.Imported().Path(), true
}

// isStandardLibraryPath reports whether an import path belongs to the standard
// library. Standard library paths have no dot in their first element, while
// module and local package paths are domain qualified.
func isStandardLibraryPath(path string) bool {
	if path == "" {
		return false
	}

	// a package built from go's own source is treated like any other package
	// of the program, not like one the runtime answers for
	if sourceBuiltStdlib[path] {
		return false
	}

	// "C" and "unsafe" are not in the list of packages with source, but they are
	// the language's own.
	return standardLibraryPaths[path] || path == "unsafe" || path == "C"
}

func (e *emitter) checkSupportedPackageSelector(selector *ast.SelectorExpr) error {
	pkg, name, ok := e.packageSelectorName(selector)
	if !ok {
		return nil
	}

	// a package built from go's own source only exists when the program is
	// compiled as a module. a single file has nowhere to build it into, and
	// compiling it anyway would write calls to a package that isn't there
	if path, resolved := e.packageImportPath(selector); resolved && sourceBuiltStdlib[path] && e.selfPackagePath == "" {
		return e.unsupportedStdlibError(e.positionOf(selector),
			"package %q is not available in the JavaScript standard library for a single file: it is built from go's source, which needs a module; run go mod init in the directory and compile the directory", path)
	}

	// Local and third-party packages are not part of the standard library
	// surface this check governs.
	if path, resolved := e.packageImportPath(selector); resolved && !isStandardLibraryPath(path) {
		return nil
	}

	// html/template is refused on purpose rather than answered. It exists to
	// escape each value for the context it lands in, and the JavaScript runtime
	// does no contextual auto-escaping, so answering it would write unescaped
	// HTML — a silent cross-site scripting hole that Go never had. Failing to
	// refusing to compile is the safe answer; the program is told to escape explicitly.
	if path, resolved := e.packageImportPath(selector); resolved && path == "html/template" {
		return e.unsupportedStdlibError(e.positionOf(selector),
			"html/template is not available in the JavaScript standard library: the runtime does no contextual auto-escaping, so a compiled html/template program would emit unescaped HTML; escape the values yourself or use text/template")
	}

	position := e.positionOf(selector)

	// Pointer arithmetic has no meaning for the values this runtime emits: a Go
	// pointer is already a JavaScript value and carries no bytes to step over.
	// Refusing it here keeps the emitter from writing a partial call that no
	// JavaScript engine could read.
	if path, resolved := e.packageImportPath(selector); resolved && path == "unsafe" && name == "Add" {
		return e.unsupportedStdlibError(position,
			"unsafe.Add is not available in the JavaScript standard library: JavaScript values have no bytes to step over")
	}

	key := pkg

	// Two standard library packages can share a local identifier, so prefer
	// the resolved import path over the identifier alone.
	if path, resolved := e.packageImportPath(selector); resolved {
		if _, known := supportedStdlibPackages[path]; known {
			key = path
		}
	}

	functions, supported := supportedStdlibPackages[key]
	if !supported {
		return e.unsupportedStdlibError(position,
			"package %q is not available in the JavaScript standard library; supported packages: %s",
			pkg, strings.Join(knownStdlibPackageNames(), ", "),
		)
	}

	if packageConstants[key+"."+name] != "" || packageTypes[key+"."+name] != "" {
		return nil
	}

	if functions[name] {
		return nil
	}

	return e.unsupportedStdlibError(position,
		"function %s.%s is not available in the JavaScript standard library", pkg, name)
}

func knownStdlibPackageNames() []string {
	names := make([]string, 0, len(supportedStdlibPackages))

	for name := range supportedStdlibPackages {
		if isStdlibPkgAlias(name) {
			continue
		}

		names = append(names, name)
	}

	sort.Strings(names)

	return names
}

// SupportedStdlibPackageFuncs reports the symbols the runtime answers for,
// keyed by the name the registry knows them under (mostly import paths). This
// is the inventory the documentation and the gap-report tool ask for, so it
// lives here next to the maps it describes.
func SupportedStdlibPackageFuncs() map[string][]string {
	inventory := make(map[string][]string, len(supportedStdlibPackages))

	for pkg, symbols := range supportedStdlibPackages {
		list := make([]string, 0, len(symbols))
		for name := range symbols {
			list = append(list, name)
		}
		sort.Strings(list)
		inventory[pkg] = list
	}

	return inventory
}

// SupportedStdlibSymbols reports every name the runtime answers for, which is
// the functions of the registry together with the constants and the types it
// writes real code for, grouped by the name the registry knows each package
// under. This is the count that really says how much of a package a program
// can reach.
func SupportedStdlibSymbols() map[string][]string {
	symbols := SupportedStdlibPackageFuncs()

	collect := func(store map[string]string) {
		for key := range store {
			dot := strings.LastIndex(key, ".")
			if dot <= 0 || dot == len(key)-1 {
				continue
			}

			pkg, name := key[:dot], key[dot+1:]
			list := symbols[pkg]
			found := false
			for _, existing := range list {
				if existing == name {
					found = true
					break
				}
			}
			if !found {
				symbols[pkg] = append(list, name)
			}
		}
	}

	collect(packageConstants)
	collect(packageTypes)
	collect(reportOnlyTypes)

	// The variables a package answers for are counted like the rest, but only
	// for packages the registry already knows: a sentinel such as syscall's is
	// reachable by a selector yet syscall is not a supported package, so it
	// must not invent a row of its own.
	collectVars := func(store map[string]string) {
		for key := range store {
			dot := strings.LastIndex(key, ".")
			if dot <= 0 || dot == len(key)-1 {
				continue
			}

			pkg, name := key[:dot], key[dot+1:]
			list, known := symbols[pkg]
			if !known {
				continue
			}

			found := false
			for _, existing := range list {
				if existing == name {
					found = true
					break
				}
			}
			if !found {
				symbols[pkg] = append(list, name)
			}
		}
	}

	collectVars(packageVarValues)
	collectVars(packageVarTypes)

	for pkg := range symbols {
		sort.Strings(symbols[pkg])
	}

	return symbols
}

// reportOnlyTypes are the named types the runtime answers for with a value of
// its own but that are not built by a registered constructor, such as
// strings.Reader, which is handed back by the NewReader function that makes it.
// They are counted as covered in the support report even though a zero value of
// them has no constructor of its own to be built from.
var reportOnlyTypes = map[string]string{
	"url.Error":                         "",
	"url.EscapeError":                   "",
	"url.InvalidHostError":              "",
	"url.Userinfo":                      "",
	"url.Values":                        "",
	"flag.ErrorHandling":                "",
	"flag.Flag":                         "",
	"flag.FlagSet":                      "",
	"flag.Getter":                       "",
	"flag.Value":                        "",
	"math/rand.Rand":                    "",
	"math/rand.Source":                  "",
	"math/rand.Source64":                "",
	"math/rand.Zipf":                    "",
	"fmt.Formatter":                     "",
	"fmt.GoStringer":                    "",
	"fmt.ScanState":                     "",
	"fmt.Scanner":                       "",
	"fmt.State":                         "",
	"fmt.Stringer":                      "",
	"json.Decoder":                      "",
	"json.Delim":                        "",
	"json.Encoder":                      "",
	"json.InvalidUTF8Error":             "",
	"json.InvalidUnmarshalError":        "",
	"json.Marshaler":                    "",
	"json.MarshalerError":               "",
	"json.Number":                       "",
	"json.RawMessage":                   "",
	"json.SyntaxError":                  "",
	"json.Token":                        "",
	"json.UnmarshalFieldError":          "",
	"json.UnmarshalTypeError":           "",
	"json.Unmarshaler":                  "",
	"json.UnsupportedTypeError":         "",
	"json.UnsupportedValueError":        "",
	"bufio.ReadWriter":                  "",
	"bufio.Reader":                      "",
	"bufio.Scanner":                     "",
	"bufio.SplitFunc":                   "",
	"bufio.Writer":                      "",
	"strings.Reader":                    "",
	"strings.Replacer":                  "",
	"bytes.Reader":                      "",
	"sort.IntSlice":                     "",
	"sort.StringSlice":                  "",
	"sort.Float64Slice":                 "",
	"sort.Interface":                    "",
	"container/heap.Interface":          "",
	"context.CancelCauseFunc":           "",
	"context.CancelFunc":                "",
	"context.Context":                   "",
	"io.ByteReader":                     "",
	"io.ByteScanner":                    "",
	"io.ByteWriter":                     "",
	"io.Closer":                         "",
	"io.LimitedReader":                  "",
	"io.OffsetWriter":                   "",
	"io.PipeReader":                     "",
	"io.PipeWriter":                     "",
	"io.ReadCloser":                     "",
	"io.ReadSeekCloser":                 "",
	"io.ReadSeeker":                     "",
	"io.ReadWriteCloser":                "",
	"io.ReadWriteSeeker":                "",
	"io.ReadWriter":                     "",
	"io.Reader":                         "",
	"io.ReaderAt":                       "",
	"io.ReaderFrom":                     "",
	"io.RuneReader":                     "",
	"io.RuneScanner":                    "",
	"io.SectionReader":                  "",
	"io.Seeker":                         "",
	"io.StringWriter":                   "",
	"io.WriteCloser":                    "",
	"io.WriteSeeker":                    "",
	"io.Writer":                         "",
	"io.WriterAt":                       "",
	"io.WriterTo":                       "",
	"binary.ByteOrder":                  "",
	"binary.AppendByteOrder":            "",
	"encoding/binary.ByteOrder":         "",
	"encoding/binary.AppendByteOrder":   "",
	"filepath.WalkFunc":                 "",
	"sync.Locker":                       "",
	"time.Duration":                     "",
	"time.Location":                     "",
	"time.Month":                        "",
	"time.ParseError":                   "",
	"time.Time":                         "",
	"time.Ticker":                       "",
	"time.Timer":                        "",
	"time.Weekday":                      "",
	"cmp.Ordered":                       "",
	"hash/crc32.Table":                  "",
	"crc32.Table":                       "",
	"hash/crc64.Table":                  "",
	"crc64.Table":                       "",
	"hex.InvalidByteError":              "",
	"encoding/hex.InvalidByteError":     "",
	"base64.CorruptInputError":          "",
	"encoding/base64.CorruptInputError": "",
	"strconv.NumError":                  "",
}

func isStdlibPkgAlias(name string) bool {
	for _, aliases := range stdlibPkgAliases {
		for _, alias := range aliases {
			if alias == name {
				return true
			}
		}
	}

	return false
}

// standard library packages the runtime has no shim for but that are plain go,
// so they're compiled from go's own source the way a library from the module
// cache is. only packages checked to build and to match go run are listed,
// anything else is still a compile error saying it isn't there.
var sourceBuiltStdlib = map[string]bool{
	"compress/bzip2":       true,
	"compress/flate":       true,
	"compress/gzip":        true,
	"compress/zlib":        true,
	"container/ring":       true,
	"encoding/ascii85":     true,
	"compress/lzw":         true,
	"encoding/xml":         true,
	"text/scanner":         true,
	"go/token":             true,
	"go/scanner":           true,
	"archive/tar":          true,
	"archive/zip":          true,
	"image":                true,
	"image/png":            true,
	"image/color":          true,
	"internal/godebug":     true,
	"encoding/asn1":        true,
	"internal/saferio":     true,
	"encoding/base32":      true,
	"encoding/pem":         true,
	"mime":                 true,
	"mime/quotedprintable": true,
	"net/mail":             true,
	"net/textproto":        true,
}

// IsSourceBuiltStdlib says whether a standard library package is compiled from
// its source instead of being answered by the runtime.
func IsSourceBuiltStdlib(path string) bool {
	return sourceBuiltStdlib[path]
}
