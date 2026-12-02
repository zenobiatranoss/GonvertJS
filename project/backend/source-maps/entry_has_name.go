package sourcemaps

// HasName reports whether entry has name.
func (e Entry) HasName() bool { return e.Name != "" }
