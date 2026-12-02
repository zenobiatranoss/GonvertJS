package profiles

// HasFormatField reports whether profile has format.
func (p Profile) HasFormatField() bool { return p.Format != "" }
