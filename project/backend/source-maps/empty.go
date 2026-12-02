package sourcemaps

// Empty reports whether the builder has no entries.
func (b *Builder) Empty() bool { return len(b.entries) == 0 }
