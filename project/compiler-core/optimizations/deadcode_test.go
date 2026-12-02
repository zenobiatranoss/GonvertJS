package optimizations

import "testing"

func TestDeadCodePass(t *testing.T) {
	var p Pass = DeadCodePass{}
	out, err := p.Apply([]byte("x"))
	if err != nil || string(out) != "x" {
		t.Fatalf("%q %v", out, err)
	}
}
