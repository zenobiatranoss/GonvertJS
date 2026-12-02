package shims

import "testing"

func TestStatus(t *testing.T) {
	for _, s := range []Status{StatusImplemented, StatusPartial, StatusStub, StatusMissing} {
		if s == "" {
			t.Fatal("empty")
		}
	}
}
