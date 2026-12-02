package public

import "testing"

func TestErrorCode(t *testing.T) {
	e := &Error{Code: "C", Message: "m"}
	if e.Code != "C" {
		t.Fatalf("%#v", e)
	}
}
