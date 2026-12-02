package sourcemaps

// HasGeneratedLine reports whether entry has generated line.
func (e Entry) HasGeneratedLine() bool { return e.GeneratedLine > 0 }
