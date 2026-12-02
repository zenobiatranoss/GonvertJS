package parser

import "testing"

func TestRecoveryMode(t *testing.T) {
	if RecoveryStop == RecoveryContinue {
		t.Fatal("same")
	}
}
