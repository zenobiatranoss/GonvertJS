package sourcemaps

import "testing"

func TestBuilderEmpty(t *testing.T) {
	var b Builder
	if len(b.Entries()) != 0 {
		t.Fatal("expected empty")
	}
}
