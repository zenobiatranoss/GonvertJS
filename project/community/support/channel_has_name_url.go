package support

// HasNameURL reports whether channel has name and URL.
func (c Channel) HasNameURL() bool { return c.Name != "" && c.URL != "" }
