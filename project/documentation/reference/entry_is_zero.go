package reference

// IsZero reports whether entry is zero.
func (e Entry) IsZero() bool { return e.Name == "" && e.Path == "" && e.Summary == "" }
