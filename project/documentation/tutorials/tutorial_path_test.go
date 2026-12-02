package tutorials

import "testing"

func TestTutorialPath(t *testing.T) {
	t0 := Tutorial{Path: "p"}
	if t0.Path != "p" {
		t.Fatalf("%#v", t0)
	}
}
