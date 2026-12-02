package audits

import "testing"

func TestFindingDetail(t *testing.T) {
	f := Finding{Detail: "d"}
	if f.Detail != "d" {
		t.Fatalf("%#v", f)
	}
}
