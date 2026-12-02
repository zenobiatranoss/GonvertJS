package diagnostics

import "fmt"

// Format returns a human-readable diagnostic string.
func Format(d Diagnostic) string {
	if d.File == "" {
		return fmt.Sprintf("%s: %s", d.Severity, d.Message)
	}
	return fmt.Sprintf("%s:%d:%d: %s: %s", d.File, d.Line, d.Column, d.Severity, d.Message)
}
