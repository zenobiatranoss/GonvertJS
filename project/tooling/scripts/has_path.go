package scripts

// HasPath reports whether script has path.
func (s Script) HasPath() bool { return s.Path != "" }
