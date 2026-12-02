package contributions

import "testing"

func TestGuidePath(t *testing.T) {
	g := Guide{Path: "p"}
	if g.Path != "p" {
		t.Fatalf("%#v", g)
	}
}
