package sourcemaps

import "testing"

func TestBuilderCount(t *testing.T) {
	var b Builder
	b.Add(Entry{})
	if b.Count() != 1 {
		t.Fatal(b.Count())
	}
}
