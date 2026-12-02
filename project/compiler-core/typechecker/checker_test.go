package typechecker

import "testing"

type noopChecker struct{}

func (noopChecker) Check(CheckInput) (CheckResult, error) { return CheckResult{}, nil }
func TestChecker(t *testing.T) {
	var c Checker = noopChecker{}
	_, err := c.Check(CheckInput{})
	if err != nil {
		t.Fatal(err)
	}
}
