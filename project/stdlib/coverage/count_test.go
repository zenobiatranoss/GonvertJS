package coverage

import "testing"

func TestCount(t *testing.T) {
	if Count([]interface{}{1, 2}) != 2 {
		t.Fatal("bad")
	}
}
