package values

import "testing"

func TestConversionErrorFields(t *testing.T) {
	e := &ConversionError{From: "a", To: "b"}
	if e.From != "a" {
		t.Fatalf("%#v", e)
	}
}
