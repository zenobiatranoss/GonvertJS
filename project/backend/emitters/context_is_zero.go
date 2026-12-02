package emitters

// IsZero reports whether context is zero.
func (c Context) IsZero() bool { return c.PackageName == "" && c.FileName == "" && c.Indent == 0 }
