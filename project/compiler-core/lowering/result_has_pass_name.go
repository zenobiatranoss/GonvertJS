package lowering

// HasPassName reports whether result has pass name.
func (r Result) HasPassName() bool { return r.PassName != "" }
