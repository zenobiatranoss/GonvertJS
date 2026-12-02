package parser

import "testing"

func TestRecoveryPolicy(t *testing.T) {
	p := RecoveryPolicy{Mode: RecoveryContinue, MaxDiagnostics: 10}
	if p.MaxDiagnostics != 10 {
		t.Fatalf("%#v", p)
	}
}
