package parser

import "testing"

func TestSeverityString(t *testing.T) {
	if SeverityError.String() != "error" {
		t.Fatal(SeverityError.String())
	}
}
