package audits

import "testing"

func TestAuditSummary(t *testing.T) {
	a := Audit{Summary: "s"}
	if a.Summary != "s" {
		t.Fatalf("%#v", a)
	}
}
