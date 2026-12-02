package audits

import "testing"

func TestAuditScope(t *testing.T) {
	a := Audit{Scope: "s"}
	if a.Scope != "s" {
		t.Fatalf("%#v", a)
	}
}
