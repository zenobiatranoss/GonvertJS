package migration

import "testing"

func TestStepTo(t *testing.T) {
	s := Step{To: "b"}
	if s.To != "b" {
		t.Fatalf("%#v", s)
	}
}
