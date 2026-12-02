package incidents

import "testing"

func TestSeverityString(t *testing.T) {
	if string(SeverityCritical) != "critical" {
		t.Fatal(SeverityCritical)
	}
}
