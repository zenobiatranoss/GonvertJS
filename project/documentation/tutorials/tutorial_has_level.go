package tutorials

// HasLevel reports whether tutorial has level.
func (t Tutorial) HasLevel() bool { return t.Level != "" }
