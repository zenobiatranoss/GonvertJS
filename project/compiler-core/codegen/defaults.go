package codegen

// DefaultOptions returns default codegen options.
func DefaultOptions() Options {
	return Options{ModuleFormat: ModuleCommonJS, SourceMap: false, Compact: false}
}
