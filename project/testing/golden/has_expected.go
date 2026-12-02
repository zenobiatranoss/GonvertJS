package golden

// HasExpected reports whether expected output is set.
func (c Case) HasExpected() bool { return c.Expected != "" }
