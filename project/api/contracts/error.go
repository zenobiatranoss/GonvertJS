package contracts

import "fmt"

// Violation describes a contract violation.
type Violation struct {
	Contract string
	Message  string
}

func (v *Violation) Error() string {
	return fmt.Sprintf("%s: %s", v.Contract, v.Message)
}
