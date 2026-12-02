package sourcemaps

import "testing"

func TestBuilderEmptyCheck(t *testing.T) {
	var b Builder
	if !b.Empty() {
		t.Fatal("expected empty")
	}
	b.Add(Entry{})
	if b.Empty() {
		t.Fatal("expected non-empty")
	}
}
