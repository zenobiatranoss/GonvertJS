package sourcemaps

// HasEntries reports whether any entries exist.
func (b *Builder) HasEntries() bool { return !b.Empty() }
