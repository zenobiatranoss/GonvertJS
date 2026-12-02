package parser

import "testing"

func TestSeverityValues(t *testing.T) {
	if SeverityError == SeverityWarning {
		t.Fatal("same")
	}
}
