package javascript

// ParseModuleFormat parses a module format string.
func ParseModuleFormat(s string) (ModuleFormat, bool) {
	switch ModuleFormat(s) {
	case FormatCommonJS, FormatESM:
		return ModuleFormat(s), true
	default:
		return "", false
	}
}
