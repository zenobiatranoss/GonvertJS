package guides

import "testing"

func TestCount(t *testing.T) {
	if Count([]Guide{{}}) != 1 {
		t.Fatal("bad")
	}
}
