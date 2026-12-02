package audits

import "testing"

func TestAuditFields(t *testing.T) {
	a := Audit{ID: "1", Scope: "s", Status: "open", Summary: "sum"}
	if a.Summary == "" {
		t.Fatalf("%#v", a)
	}
}
