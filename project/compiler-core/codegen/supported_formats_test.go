package codegen

import "testing"

func TestSupportedFormats(t *testing.T) {
	if len(SupportedFormats()) != 2 {
		t.Fatal(SupportedFormats())
	}
}
