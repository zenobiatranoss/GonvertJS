package support

import "testing"

func TestRequestFields(t *testing.T) {
	r := Request{Title: "t", Channel: "c", Details: "d"}
	if r.Details != "d" {
		t.Fatalf("%#v", r)
	}
}
