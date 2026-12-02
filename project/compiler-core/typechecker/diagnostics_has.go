package typechecker

// HasDiagnostics reports whether any diagnostics exist.
func (r CheckResult) HasDiagnostics() bool { return len(r.Diagnostics) > 0 }
