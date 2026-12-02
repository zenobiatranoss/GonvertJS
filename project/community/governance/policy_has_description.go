package governance

// HasDescription reports whether policy has description.
func (p Policy) HasDescription() bool { return p.Description != "" }
