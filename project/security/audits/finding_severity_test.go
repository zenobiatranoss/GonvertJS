package audits

import "testing"

func TestFindingSeverity(t *testing.T) {
	f := Finding{Severity: "high"}
	if f.Severity != "high" {
		t.Fatalf("%#v", f)
	}
}
