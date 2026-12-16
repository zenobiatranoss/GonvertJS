package javascript

import (
	"encoding/base64"
	"encoding/json"
	"regexp"
	"strings"
)

// one go file the output came from. content is embedded in the map so devtools
// can show the original without hitting the disk.
type SourceMapSource struct {
	Name    string
	Content string
}

// a spot in an original file. all three are zero based, which is what the
// source map format wants.
type sourceMapLocation struct {
	source int
	line   int
	column int
}

// an inverted index of one source file: token -> every place it shows up.
type sourceMapFile struct {
	tokens map[string][]sourceMapLocation
}

// words and numbers. punctuation tells us nothing about where we are.
var sourceMapTokenPattern = regexp.MustCompile(`[\pL_$][\pL\pN_$]*|[0-9]+(?:\.[0-9]+)?`)

// js keywords. they appear on half the generated lines and on none of the
// spots we could usefully point at, so they get no vote.
var sourceMapCommonTokens = map[string]bool{
	"break": true, "case": true, "catch": true, "class": true, "const": true,
	"continue": true, "default": true, "delete": true, "do": true, "else": true,
	"export": true, "extends": true, "false": true, "finally": true, "for": true,
	"function": true, "if": true, "import": true, "in": true, "instanceof": true,
	"let": true, "new": true, "null": true, "return": true, "switch": true,
	"this": true, "throw": true, "true": true, "try": true, "typeof": true,
	"undefined": true, "var": true, "void": true, "while": true, "with": true,
	"yield": true,
}

// tacks an inline (data: url) source map onto generated js. if marshalling fails
// we hand back the code untouched, because a missing map beats a missing program.
func AppendInlineSourceMap(generated string, sources []SourceMapSource) string {
	if len(sources) == 0 {
		return generated
	}

	payload := buildSourceMap(generated, sources)
	data, err := json.Marshal(payload)
	if err != nil {
		return generated
	}

	encoded := base64.StdEncoding.EncodeToString(data)
	comment := "//# sourceMappingURL=data:application/json;base64," + encoded

	if generated == "" {
		return comment
	}

	// both branches end up identical on purpose: the comment is appended directly
	// and a trailing newline is already part of generated.
	if strings.HasSuffix(generated, "\n") {
		return generated + comment
	}

	return generated + comment
}

// there is no real position tracking in the emitter, so this guesses. every
// generated line is matched against the go source by the identifiers it uses.
// the result is coarse (one mapping per line) but good enough for stack traces.
// mappings stay nil when nothing matched, which keeps the field valid.
func buildSourceMap(generated string, sources []SourceMapSource) map[string]any {
	files := make([]sourceMapFile, len(sources))
	for index, source := range sources {
		files[index] = indexSourceMapSource(source, index)
	}

	lines := strings.Split(generated, "\n")
	mappings := make([]string, len(lines))
	previous := sourceMapLocation{}
	mapped := false

	for generatedLine, line := range lines {
		location, ok := findSourceMapLocation(line, files)
		if !ok {
			continue
		}

		// each segment is: generated column (always 0), source index, source line,
		// source column. all but the first are deltas against the previous segment.
		segment := vlq(0)
		segment += vlq(location.source - previous.source)
		segment += vlq(location.line - previous.line)
		segment += vlq(location.column - previous.column)

		mappings[generatedLine] = segment
		previous = location
		mapped = true
	}

	if !mapped {
		mappings = nil
	}

	sourceNames := make([]string, len(sources))
	sourceContents := make([]string, len(sources))
	for index, source := range sources {
		sourceNames[index] = source.Name
		sourceContents[index] = source.Content
	}

	return map[string]any{
		"version":        3,
		"sources":        sourceNames,
		"names":          []string{},
		"mappings":       strings.Join(mappings, ";"),
		"sourcesContent": sourceContents,
	}
}

// reads every token of a source file into the index. keywords are skipped.
func indexSourceMapSource(source SourceMapSource, sourceIndex int) sourceMapFile {
	file := sourceMapFile{
		tokens: make(map[string][]sourceMapLocation),
	}

	for lineIndex, line := range strings.Split(source.Content, "\n") {
		for _, match := range sourceMapTokenPattern.FindAllStringIndex(line, -1) {
			token := line[match[0]:match[1]]
			if token == "" || sourceMapCommonTokens[strings.ToLower(token)] {
				continue
			}

			file.tokens[token] = append(file.tokens[token], sourceMapLocation{
				source: sourceIndex,
				line:   lineIndex,
				column: match[0],
			})
		}
	}

	return file
}

// picks the most plausible original location for one generated line.
// rare identifiers score high (weight is 1/occurrences), so a line mentioning
// a unique function name lands on that function. ties go to the earlier line,
// and a best score under 0.75 means we would be making it up, so no mapping.
func findSourceMapLocation(line string, files []sourceMapFile) (sourceMapLocation, bool) {
	matches := sourceMapTokenPattern.FindAllStringIndex(line, -1)
	if len(matches) == 0 {
		return sourceMapLocation{}, false
	}

	tokens := make(map[string]bool)
	for _, match := range matches {
		token := line[match[0]:match[1]]
		if token == "" || sourceMapCommonTokens[strings.ToLower(token)] {
			continue
		}
		tokens[token] = true
	}

	if len(tokens) == 0 {
		return sourceMapLocation{}, false
	}

	candidates := make(map[sourceMapLocation]float64)

	for _, file := range files {
		for token := range tokens {
			locations := file.tokens[token]
			if len(locations) == 0 {
				continue
			}

			weight := 1.0 / float64(len(locations))
			for _, location := range locations {
				candidates[location] += weight
			}
		}
	}

	var best sourceMapLocation
	var bestScore float64
	found := false

	for location, score := range candidates {
		if !found || score > bestScore || score == bestScore && location.line < best.line {
			best = location
			bestScore = score
			found = true
		}
	}

	if !found || bestScore < 0.75 {
		return sourceMapLocation{}, false
	}

	return best, true
}

// base64 variable length quantity, the encoding source maps use for numbers.
// the sign lives in the lowest bit and every 5-bit group carries a continuation flag.
func vlq(value int) string {
	sign := 0
	if value < 0 {
		sign = 1
		value = -value
	}

	value = (value << 1) | sign

	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

	var b strings.Builder
	for {
		digit := value & 31
		value >>= 5

		if value != 0 {
			digit |= 32
		}

		b.WriteByte(alphabet[digit])

		if value == 0 {
			break
		}
	}

	return b.String()
}
