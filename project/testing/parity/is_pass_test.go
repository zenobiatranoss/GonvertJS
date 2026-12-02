package parity

import "testing"

func TestIsPass(t *testing.T) {
	if !(Result{Passed: true}).IsPass() {
		t.Fatal("expected pass")
	}
	if (Result{Passed: false}).IsPass() {
		t.Fatal("expected fail")
	}
}
