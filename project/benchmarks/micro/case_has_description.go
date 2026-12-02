package micro

// HasDescription reports whether case has description.
func (c Case) HasDescription() bool { return c.Description != "" }
