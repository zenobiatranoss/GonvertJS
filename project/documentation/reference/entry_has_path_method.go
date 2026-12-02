package reference

// HasPathField reports whether entry has path.
func (e Entry) HasPathField() bool { return e.Path != "" }
