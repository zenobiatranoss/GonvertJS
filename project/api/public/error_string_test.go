package public

import "testing"

func TestErrorString(t *testing.T) {
	e := &Error{Code: "c", Message: "m"}
	if e.String() != "c: m" {
		t.Fatal(e.String())
	}
}
