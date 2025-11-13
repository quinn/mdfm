package mdfm

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
	yaml "gopkg.in/yaml.v3"
)

var (
	errNoFrontmatter = errors.New("no frontmatter detected")
)

// ParseFrontmatterFile reads a file and extracts/decodes its frontmatter if present.
// Supported delimiters and formats:
//   YAML: '---' ... '---'
//   TOML: '+++' ... '+++'
//
// If no frontmatter is present, it returns an empty map and nil error.
func ParseFrontmatterFile(path string) (map[string]any, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	fm, _, err := ParseFrontmatter(bytes.NewReader(b))
	if err != nil && !errors.Is(err, errNoFrontmatter) {
		return nil, err
	}
	if fm == nil {
		return map[string]any{}, nil
	}
	return fm, nil
}

// ParseFrontmatter reads from r and returns the decoded frontmatter map and the remaining content.
// Returns errNoFrontmatter if a delimited block is not found at the beginning.
func ParseFrontmatter(r io.Reader) (map[string]any, []byte, error) {
	br := bufio.NewReader(r)
	b, err := io.ReadAll(br)
	if err != nil {
		return nil, nil, err
	}
	// Strip BOM if present
	b = stripBOM(b)

	if len(b) == 0 {
		return nil, nil, errNoFrontmatter
	}
	// Detect delimiter on the very first line
	line, rest, ok := readFirstLine(b)
	if !ok {
		return nil, nil, errNoFrontmatter
	}
	lineTrim := strings.TrimRight(line, "\r")
	var (
		delim string
		kind  string // "yaml" or "toml"
	)
	switch lineTrim {
	case "---":
		delim = "---"
		kind = "yaml"
	case "+++":
		delim = "+++"
		kind = "toml"
	default:
		return nil, nil, errNoFrontmatter
	}

	// Find closing delimiter on a line by itself
	block, after, ok := extractDelimitedBlock(rest, delim)
	if !ok {
		return nil, nil, errNoFrontmatter
	}

	var fm map[string]any
	switch kind {
	case "yaml":
		if err := yaml.Unmarshal(block, &fm); err != nil {
			return nil, nil, err
		}
		fm = normalizeMap(fm)
	case "toml":
		if err := toml.Unmarshal(block, &fm); err != nil {
			return nil, nil, err
		}
		fm = normalizeMap(fm)
	}
	return fm, after, nil
}

func stripBOM(b []byte) []byte {
	if len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF {
		return b[3:]
	}
	return b
}

func readFirstLine(b []byte) (line string, rest []byte, ok bool) {
	if len(b) == 0 {
		return "", nil, false
	}
	// Find LF
	i := bytes.IndexByte(b, '\n')
	if i == -1 {
		// single line file
		return string(b), nil, true
	}
	return string(b[:i]), b[i+1:], true
}

// extractDelimitedBlock assumes that the first line was the opening delimiter.
// It then scans rest to find a line that equals delim (CRLF or LF accepted).
// Returns the bytes between the delimiters and the rest of the file after the closing delimiter+newline.
func extractDelimitedBlock(rest []byte, delim string) (block []byte, after []byte, ok bool) {
	pos := 0
	for pos < len(rest) {
		j := bytes.IndexByte(rest[pos:], '\n')
		if j == -1 {
			// last line
			line := strings.TrimRight(string(rest[pos:]), "\r")
			if line == delim {
				// No content after closing delimiter
				return rest[:pos], nil, true
			}
			break
		}
		lineStart := pos
		lineEnd := pos + j // excludes LF
		line := strings.TrimRight(string(rest[lineStart:lineEnd]), "\r")
		if line == delim {
			// return content before this line
			content := rest[:lineStart]
			// skip the newline itself
			after := rest[lineEnd+1:]
			return content, after, true
		}
		pos = lineEnd + 1
	}
	return nil, nil, false
}

// normalizeMap recursively converts map[interface{}]any keys to string keys.
func normalizeMap(m map[string]any) map[string]any {
	if m == nil { return map[string]any{} }
	res := make(map[string]any, len(m))
	for k, v := range m {
		res[k] = normalizeValue(v)
	}
	return res
}

func normalizeValue(v any) any {
	switch vv := v.(type) {
	case map[string]any:
		return normalizeMap(vv)
	case map[any]any:
		m := make(map[string]any, len(vv))
		for k, val := range vv {
			m[asString(k)] = normalizeValue(val)
		}
		return m
	case []any:
		for i := range vv {
			vv[i] = normalizeValue(vv[i])
		}
		return vv
	default:
		return v
	}
}

func asString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	default:
		return strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(fmtAny(v), "\n", " "), "\r", " "))
	}
}

func fmtAny(v any) string {
	s := ""
	switch vv := v.(type) {
	case string:
		s = vv
	default:
		s = strings.TrimSpace(strings.TrimRight(strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(toString(v)), "\n", " "), "\r", " "), " "))
	}
	return s
}

// toString provides a best-effort stringification (without JSON).
func toString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []byte:
		return string(t)
	default:
		return strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(fmt.Sprintf("%v", v), "\n", " "), "\r", " "))
	}
}
