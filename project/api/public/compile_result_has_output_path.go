package public

// HasOutputPath reports whether compile result has output path.
func (r CompileResult) HasOutputPath() bool { return r.OutputPath != "" }
