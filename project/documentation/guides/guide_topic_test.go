package guides

import "testing"

func TestGuideTopic(t *testing.T) {
	g := Guide{Topic: "t"}
	if g.Topic != "t" {
		t.Fatalf("%#v", g)
	}
}
