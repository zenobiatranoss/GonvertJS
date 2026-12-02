package diagnostics

import "testing"

func TestSeverityIsError(t *testing.T) {
	if !SeverityError.IsError() {
		t.Fatal("expected")
	}
}
