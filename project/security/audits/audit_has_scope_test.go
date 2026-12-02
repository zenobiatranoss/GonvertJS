package audits

import "testing"

func TestAuditHasScope(t *testing.T) {
	if !(Audit{Scope: "s"}).HasScope() {
		t.Fatal("expected")
	}
}
