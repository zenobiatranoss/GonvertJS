package packages

import "testing"

func TestMathPackages(t *testing.T) {
	if len(MathPackages()) == 0 {
		t.Fatal("empty")
	}
}
