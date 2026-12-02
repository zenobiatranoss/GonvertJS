package public

import "testing"

func TestErrorMessage(t *testing.T) {
	e := &Error{Message: "m"}
	if e.Message != "m" {
		t.Fatalf("%#v", e)
	}
}
