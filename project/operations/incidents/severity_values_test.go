package incidents

import "testing"

func TestSeverityValues(t *testing.T) {
	if SeverityLow == SeverityHigh {
		t.Fatal("same")
	}
}
