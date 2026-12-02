package advanced

import "testing"

func TestExamplePath(t *testing.T) {
	e := Example{Path: "p"}
	if e.Path != "p" {
		t.Fatalf("%#v", e)
	}
}
