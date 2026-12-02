package releasenotes

import "testing"

func TestCount(t *testing.T) {
	if Count([]Note{{}}) != 1 {
		t.Fatal("bad")
	}
}
