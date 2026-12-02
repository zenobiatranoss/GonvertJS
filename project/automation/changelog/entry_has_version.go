package changelog

// HasVersion reports whether entry has version.
func (e Entry) HasVersion() bool { return e.Version != "" }
