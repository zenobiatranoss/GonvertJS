package support

// HasTitle reports whether request has title.
func (r Request) HasTitle() bool { return r.Title != "" }
