package values

import "testing"

func TestConversionError(t *testing.T) {
	e := &ConversionError{From: "string", To: "int"}
	if e.Error() != "cannot convert string to int" {
		t.Fatalf("got %q", e.Error())
	}
}
