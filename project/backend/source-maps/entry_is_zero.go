package sourcemaps

// IsZero reports whether entry is zero.
func (e Entry) IsZero() bool {
	return e.GeneratedLine == 0 && e.GeneratedColumn == 0 && e.SourceFile == "" && e.SourceLine == 0 && e.SourceColumn == 0 && e.Name == ""
}
