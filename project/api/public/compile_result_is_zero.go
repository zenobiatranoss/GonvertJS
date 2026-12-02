package public

// IsZero reports whether compile result is zero.
func (r CompileResult) IsZero() bool { return r.OutputPath == "" && len(r.Warnings) == 0 }
