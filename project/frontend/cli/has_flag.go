package cli

// HasFlag reports whether a flag name exists.
func HasFlag(flags []Flag, name string) bool {
	_, ok := FindFlag(flags, name)
	return ok
}
