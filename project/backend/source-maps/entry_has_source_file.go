package sourcemaps

// HasSourceFile reports whether entry has source file.
func (e Entry) HasSourceFile() bool { return e.SourceFile != "" }
