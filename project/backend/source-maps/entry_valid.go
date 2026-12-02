package sourcemaps

// Valid reports whether an entry has minimal line information.
func (e Entry) Valid() bool { return e.GeneratedLine > 0 && e.SourceLine > 0 }
