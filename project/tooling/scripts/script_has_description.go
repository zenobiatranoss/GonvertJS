package scripts

// HasDescription reports whether script has description.
func (s Script) HasDescription() bool { return s.Description != "" }
