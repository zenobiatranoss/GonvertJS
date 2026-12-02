package public

import "testing"

func TestError(t *testing.T) {
	err := &Error{Code: "E1", Message: "bad"}
	if err.Error() != "E1: bad" {
		t.Fatalf("got %q", err.Error())
	}
}
