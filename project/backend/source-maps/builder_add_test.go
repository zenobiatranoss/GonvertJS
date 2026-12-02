package sourcemaps

import "testing"

func TestBuilderAdd(t *testing.T) {
	var b Builder
	b.Add(Entry{})
	b.Add(Entry{})
	if len(b.Entries()) != 2 {
		t.Fatal("expected 2")
	}
}
