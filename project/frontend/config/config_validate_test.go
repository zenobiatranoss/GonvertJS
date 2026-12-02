package config

import "testing"

func TestValidateCommonJS(t *testing.T) {
	if err := Validate(Config{ModuleFormat: "commonjs"}); err != nil {
		t.Fatal(err)
	}
}
