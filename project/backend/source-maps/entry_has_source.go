package sourcemaps

// HasSource reports whether entry has source line.
func (e Entry) HasSource() bool { return e.SourceLine > 0 }
