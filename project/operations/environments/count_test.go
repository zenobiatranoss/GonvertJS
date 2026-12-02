package environments

import "testing"

func TestCount(t *testing.T) {
	if Count([]Environment{{}}) != 1 {
		t.Fatal("bad")
	}
}
