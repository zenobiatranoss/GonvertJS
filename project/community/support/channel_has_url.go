package support

// HasURL reports whether channel has URL.
func (c Channel) HasURL() bool { return c.URL != "" }
