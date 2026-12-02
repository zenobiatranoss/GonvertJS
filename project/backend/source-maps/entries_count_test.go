package sourcemaps

import "testing"

func TestEntriesCount(t *testing.T) {
	var b Builder
	b.Add(Entry{})
	if len(b.Entries()) != 1 {
		t.Fatal("bad")
	}
}
