package sourcemaps

import "testing"

func TestBuilderClear(t *testing.T) {
	var b Builder
	b.Add(Entry{})
	b.Clear()
	if !b.Empty() {
		t.Fatal("expected empty")
	}
}
