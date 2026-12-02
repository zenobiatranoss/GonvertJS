package codegen

// ParseModuleFormat parses a module format string.
func ParseModuleFormat(s string) (ModuleFormat, bool) {
	switch ModuleFormat(s) {
	case ModuleCommonJS, ModuleESM:
		return ModuleFormat(s), true
	default:
		return "", false
	}
}
