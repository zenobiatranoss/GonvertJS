package artifacts

import "testing"

func TestCount(t *testing.T) {
	if Count([]Artifact{{}}) != 1 {
		t.Fatal("bad")
	}
}
