package public

// WarningCount returns warning count.
func (r CompileResult) WarningCount() int { return len(r.Warnings) }
