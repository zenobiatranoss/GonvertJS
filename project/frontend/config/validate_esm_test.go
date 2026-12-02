package config

import "testing"

func TestValidateESM(t *testing.T) {
	if err := Validate(Config{ModuleFormat: "esm"}); err != nil {
		t.Fatal(err)
	}
}
