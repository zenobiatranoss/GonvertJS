package audits

import "testing"

func TestAudit(t *testing.T) {
	a := Audit{ID: "A1", Scope: "runtime", Status: "open"}
	if a.ID != "A1" {
		t.Fatalf("unexpected: %#v", a)
	}
}
