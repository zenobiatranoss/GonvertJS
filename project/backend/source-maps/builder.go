package sourcemaps

// Builder collects source map entries.
type Builder struct {
	entries []Entry
}

// Add appends a mapping entry.
func (b *Builder) Add(entry Entry) {
	b.entries = append(b.entries, entry)
}

// Entries returns all mapping entries.
func (b *Builder) Entries() []Entry {
	out := make([]Entry, len(b.entries))
	copy(out, b.entries)
	return out
}
