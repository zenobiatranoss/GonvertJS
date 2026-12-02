package advanced

// HasNamePath reports whether example has name and path.
func (e Example) HasNamePath() bool { return e.Name != "" && e.Path != "" }
