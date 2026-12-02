package diagnostics

import "testing"

func TestSeverityString(t *testing.T) {
	if string(SeverityError) != "error" {
		t.Fatal(SeverityError)
	}
}
