package codegen

// SupportedFormats returns supported module formats.
func SupportedFormats() []ModuleFormat {
	return []ModuleFormat{ModuleCommonJS, ModuleESM}
}
