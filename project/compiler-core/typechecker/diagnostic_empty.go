package typechecker

// IsEmpty reports whether diagnostic is empty.
func (d Diagnostic) IsEmpty() bool { return d.Code == "" && d.Message == "" }
