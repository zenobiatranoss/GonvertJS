package support

import "testing"

func TestRequestChannel(t *testing.T) {
	r := Request{Channel: "c"}
	if r.Channel != "c" {
		t.Fatalf("%#v", r)
	}
}
