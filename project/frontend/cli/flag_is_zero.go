package cli

// IsZero reports whether flag is zero.
func (f Flag) IsZero() bool {
	return f.Name == "" && f.Description == "" && f.Default == "" && !f.Required
}
