package support

import "testing"

func TestRequestHasTitle(t *testing.T) {
	if !(Request{Title: "t"}).HasTitle() {
		t.Fatal("expected")
	}
}
