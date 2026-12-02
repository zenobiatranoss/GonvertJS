package codegen

// IsValidModuleFormat reports whether a module format is supported.
func IsValidModuleFormat(s string) bool {
	_, ok := ParseModuleFormat(s)
	return ok
}
