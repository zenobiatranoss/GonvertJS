package lowering

// IsChanged reports whether lowering changed output.
func (r Result) IsChanged() bool { return r.Changed }
