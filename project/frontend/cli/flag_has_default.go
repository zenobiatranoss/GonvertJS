package cli

// HasDefault reports whether flag has a default.
func (f Flag) HasDefault() bool { return f.Default != "" }
