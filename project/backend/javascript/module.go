package javascript

// ModuleFormat identifies the output module format.
type ModuleFormat string

const (
	FormatCommonJS ModuleFormat = "commonjs"
	FormatESM      ModuleFormat = "esm"
)
