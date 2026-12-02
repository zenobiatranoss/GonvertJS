package public

// HasWarnings reports whether warnings exist.
func (r CompileResult) HasWarnings() bool { return len(r.Warnings) > 0 }
