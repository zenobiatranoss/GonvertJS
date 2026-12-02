package javascript

import "strings"

// Writer builds JavaScript source incrementally.
type Writer struct {
	buf    strings.Builder
	indent int
}

// WriteLine writes an indented line.
func (w *Writer) WriteLine(line string) {
	for i := 0; i < w.indent; i++ {
		w.buf.WriteString("\t")
	}
	w.buf.WriteString(line)
	w.buf.WriteString("\n")
}

// Indent increases indentation.
func (w *Writer) Indent() { w.indent++ }

// Dedent decreases indentation.
func (w *Writer) Dedent() {
	if w.indent > 0 {
		w.indent--
	}
}

// String returns the generated source.
func (w *Writer) String() string { return w.buf.String() }
