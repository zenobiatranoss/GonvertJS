package advanced

import "testing"

func TestExampleName(t *testing.T) {
	e := Example{Name: "n"}
	if e.Name != "n" {
		t.Fatalf("%#v", e)
	}
}
