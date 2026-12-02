package typechecker

import "testing"

func TestSeverity(t *testing.T) {
	if SeverityError == SeverityWarning {
		t.Fatal("severities should differ")
	}
}
