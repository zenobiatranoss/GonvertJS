package tutorials

// IsZero reports whether tutorial is zero.
func (t Tutorial) IsZero() bool { return t.Title == "" && t.Level == "" && t.Path == "" }
