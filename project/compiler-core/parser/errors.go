package parser

import "fmt"

// Error formats a parser diagnostic as an error string.
func (d Diagnostic) Error() string {
	if d.File == "" {
		return fmt.Sprintf("%d:%d: %s", d.Line, d.Column, d.Message)
	}
	return fmt.Sprintf("%s:%d:%d: %s", d.File, d.Line, d.Column, d.Message)
}
