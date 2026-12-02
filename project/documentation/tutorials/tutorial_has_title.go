package tutorials

// HasTitle reports whether tutorial has title.
func (t Tutorial) HasTitle() bool { return t.Title != "" }
