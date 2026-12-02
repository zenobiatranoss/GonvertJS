package cli

// HasDescription reports whether command has description.
func (c Command) HasDescription() bool { return c.Description != "" }
