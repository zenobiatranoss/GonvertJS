package audits

import "testing"

func TestAuditID(t *testing.T) {
	a := Audit{ID: "A1"}
	if a.ID != "A1" {
		t.Fatalf("%#v", a)
	}
}
