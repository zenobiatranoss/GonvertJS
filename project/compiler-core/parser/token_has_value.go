package parser

// HasValue reports whether token has value.
func (t Token) HasValue() bool { return t.Value != "" }
