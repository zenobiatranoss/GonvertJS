package parser

// IsZero reports whether token is zero.
func (t Token) IsZero() bool {
	return t.Kind == "" && t.Value == "" && t.Line == 0 && t.Column == 0 && t.Offset == 0
}
