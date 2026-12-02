package audits

import "testing"

func TestFinding(t *testing.T) {
	f := Finding{AuditID: "A1", Severity: "low", Detail: "d"}
	if f.AuditID != "A1" {
		t.Fatalf("unexpected: %#v", f)
	}
}
