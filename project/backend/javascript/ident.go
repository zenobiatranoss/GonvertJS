package javascript

// Ident returns a sanitized JavaScript identifier.
func Ident(name string) string { return SanitizeIdent(name) }
