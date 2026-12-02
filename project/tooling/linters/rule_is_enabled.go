package linters

// IsEnabled reports whether rule is enabled.
func (r Rule) IsEnabled() bool { return r.Enabled }
