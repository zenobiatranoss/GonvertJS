package support

import "testing"

func TestRequestCount(t *testing.T) {
	if RequestCount([]Request{{}}) != 1 {
		t.Fatal("bad")
	}
}
