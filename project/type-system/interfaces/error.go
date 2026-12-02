package interfaces

import "fmt"

// AssertionError describes a failed interface assertion.
type AssertionError struct {
	Interface string
	Concrete  string
}

func (e *AssertionError) Error() string {
	return fmt.Sprintf("%s does not implement %s", e.Concrete, e.Interface)
}
