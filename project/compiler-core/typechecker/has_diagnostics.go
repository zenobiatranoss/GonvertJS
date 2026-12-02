package typechecker

// Has reports whether any diagnostics exist (alias style helper).
func HasDiagnostics(items []Diagnostic) bool { return len(items) > 0 }
