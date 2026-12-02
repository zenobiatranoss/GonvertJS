package javascript

// Formats returns supported module formats.
func Formats() []ModuleFormat {
	return []ModuleFormat{FormatCommonJS, FormatESM}
}
