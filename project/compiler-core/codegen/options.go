package codegen

// ModuleFormat selects the JavaScript module format.
type ModuleFormat string

const (
	ModuleCommonJS ModuleFormat = "commonjs"
	ModuleESM      ModuleFormat = "esm"
)

// Options configures code generation.
type Options struct {
	ModuleFormat ModuleFormat
	SourceMap    bool
	Compact      bool
}
