package support

import "testing"

func TestRequestIsZero(t *testing.T) {
	if !(Request{}).IsZero() {
		t.Fatal("expected")
	}
}
