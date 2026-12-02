package parser

import "testing"

func TestOptions(t *testing.T) {
	o := Options{ParseComments: true, Recovery: RecoveryPolicy{Mode: RecoveryContinue}}
	if !o.ParseComments || o.Recovery.Mode != RecoveryContinue {
		t.Fatalf("unexpected: %#v", o)
	}
}
