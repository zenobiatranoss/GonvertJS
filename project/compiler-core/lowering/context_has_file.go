package lowering

// HasFile reports whether context has file name.
func (c Context) HasFile() bool { return c.FileName != "" }
