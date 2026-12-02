package support

import "testing"

func TestRequest(t *testing.T) {
	r := Request{Title: "help", Channel: "issues", Details: "d"}
	if r.Title == "" {
		t.Fatalf("%#v", r)
	}
}
