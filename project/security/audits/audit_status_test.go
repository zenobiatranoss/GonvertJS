package audits

import "testing"

func TestAuditStatus(t *testing.T) {
	a := Audit{ID: "1", Status: "open"}
	if a.Status != "open" {
		t.Fatalf("%#v", a)
	}
}
