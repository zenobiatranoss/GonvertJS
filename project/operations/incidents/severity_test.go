package incidents

import "testing"

func TestSeverities(t *testing.T) {
	ss := []Severity{SeverityLow, SeverityMedium, SeverityHigh, SeverityCritical}
	for _, s := range ss {
		if s == "" {
			t.Fatal("empty")
		}
	}
}
