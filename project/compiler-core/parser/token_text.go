package parser

// IsEmpty reports whether token has no value.
func (t Token) IsEmpty() bool { return t.Value == "" }
