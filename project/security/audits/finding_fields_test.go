package audits

import "testing"

func TestFindingFields(t *testing.T) {
	f := Finding{AuditID: "A", Severity: "low", Detail: "d"}
	if f.Detail != "d" {
		t.Fatalf("%#v", f)
	}
}
