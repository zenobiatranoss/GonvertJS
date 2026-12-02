package parity

import "testing"

func TestStatus(t *testing.T) {
	if StatusPass == "" || StatusFail == "" || StatusSkip == "" {
		t.Fatal("empty status")
	}
}
