package tutorials

import "testing"

func TestTutorialLevel(t *testing.T) {
	t0 := Tutorial{Level: "l"}
	if t0.Level != "l" {
		t.Fatalf("%#v", t0)
	}
}
