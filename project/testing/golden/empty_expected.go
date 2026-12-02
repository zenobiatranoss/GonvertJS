package golden

// EmptyExpected reports whether expected is empty.
func (c Case) EmptyExpected() bool { return c.Expected == "" }
