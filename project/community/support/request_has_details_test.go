package support

import "testing"

func TestRequestHasDetails(t *testing.T) {
	if !(Request{Details: "d"}).HasDetails() {
		t.Fatal("expected")
	}
}
