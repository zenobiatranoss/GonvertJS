package main

import (
	"html"
	"strings"
)

// a small, dumb highlighter for go and js. it only knows comments, strings,
// numbers and keywords, which is enough to make code readable. it runs at
// build time so the pages need no script.

var goKeywords = words("break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var")

var goBuiltins = words("true false nil iota append cap clear close copy delete len make max min new panic print println recover any bool byte comparable complex128 error float32 float64 int int8 int16 int32 int64 rune string uint uint8 uint16 uint32 uint64 uintptr")

var jsKeywords = words("async await break case catch class const continue default delete do else export extends finally for function if import in instanceof let new of return static super switch this throw try typeof var void while yield")

var jsBuiltins = words("true false null undefined")

func words(list string) map[string]bool {
	m := map[string]bool{}

	for _, w := range strings.Fields(list) {
		m[w] = true
	}

	return m
}

func isIdentStart(c byte) bool {
	return c == '_' || c == '$' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// highlight returns html for source. lang is "go" or "js"; anything else comes back escaped only.
func highlight(source, lang string) string {
	var keywords, builtins map[string]bool

	switch lang {
	case "go":
		keywords, builtins = goKeywords, goBuiltins
	case "js":
		keywords, builtins = jsKeywords, jsBuiltins
	default:
		return html.EscapeString(source)
	}

	var out strings.Builder

	span := func(class, text string) {
		out.WriteString("<span class=\"" + class + "\">" + html.EscapeString(text) + "</span>")
	}

	for i := 0; i < len(source); {
		c := source[i]

		switch {
		case strings.HasPrefix(source[i:], "//"):
			end := strings.IndexByte(source[i:], '\n')
			if end < 0 {
				end = len(source) - i
			}

			span("c", source[i:i+end])
			i += end

		case strings.HasPrefix(source[i:], "/*"):
			end := strings.Index(source[i+2:], "*/")
			if end < 0 {
				end = len(source) - i - 2
			} else {
				end += 2
			}

			span("c", source[i:i+2+end])
			i += 2 + end

		case c == '"' || c == '\'' || c == '`':
			j := i + 1

			for j < len(source) && source[j] != c {
				if source[j] == '\\' && c != '`' {
					j++
				}

				if j < len(source) && source[j] == '\n' && c != '`' {
					break
				}

				j++
			}

			if j < len(source) && source[j] == c {
				j++
			}

			if j > len(source) {
				j = len(source)
			}

			span("s", source[i:j])
			i = j

		case isDigit(c):
			j := i

			for j < len(source) && (isDigit(source[j]) || isIdentStart(source[j]) || source[j] == '.') {
				j++
			}

			span("n", source[i:j])
			i = j

		case isIdentStart(c):
			j := i

			for j < len(source) && (isIdentStart(source[j]) || isDigit(source[j])) {
				j++
			}

			word := source[i:j]

			switch {
			case keywords[word]:
				span("k", word)
			case builtins[word]:
				span("b", word)
			default:
				out.WriteString(html.EscapeString(word))
			}

			i = j

		default:
			out.WriteString(html.EscapeString(string(c)))
			i++
		}
	}

	return out.String()
}
