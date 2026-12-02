package cli

// HasName reports whether flag has name.
func (f Flag) HasName() bool { return f.Name != "" }
