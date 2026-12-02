package sourcemaps

import "testing"

func TestBuilderHasEntries(t *testing.T) {
	var b Builder
	if b.HasEntries() {
		t.Fatal("empty")
	}
	b.Add(Entry{})
	if !b.HasEntries() {
		t.Fatal("expected")
	}
}
