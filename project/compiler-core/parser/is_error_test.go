package parser

import "testing"

func TestSeverityIsError(t *testing.T) {
	if !SeverityError.IsError() {
		t.Fatal("expected")
	}
	if SeverityWarning.IsError() {
		t.Fatal("warning")
	}
}
