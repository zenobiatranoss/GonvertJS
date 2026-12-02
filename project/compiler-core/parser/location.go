package parser

import "fmt"

// Location formats a line/column location.
func Location(line, column int) string { return fmt.Sprintf("%d:%d", line, column) }
