package changelog

// IsZero reports whether entry is zero.
func (e Entry) IsZero() bool { return e.Version == "" && e.Summary == "" }
