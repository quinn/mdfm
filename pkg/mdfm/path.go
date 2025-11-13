package mdfm

import (
	"fmt"
	"strconv"
	"strings"
)

// Get returns the value at the given dot/bracket path, e.g. "author.name", "tags[0]".
// It returns (nil, false) if the path doesn't exist.
func Get(m map[string]any, path string) (any, bool) {
	if path == "" {
		return m, true
	}
	n := parsePath(path)
	var cur any = m
	for _, tok := range n {
		switch c := cur.(type) {
		case map[string]any:
			v, ok := c[tok.key]
			if !ok {
				return nil, false
			}
			cur = v
		case []any:
			if tok.idx == nil {
				return nil, false
			}
			i := *tok.idx
			if i < 0 || i >= len(c) {
				return nil, false
			}
			cur = c[i]
		default:
			return nil, false
		}
		// If an index follows, apply it
		if tok.idx != nil && tok.key != "" {
			// previous switch moved into map field, index now applies if it's a list
			if arr, ok := cur.([]any); ok {
				i := *tok.idx
				if i < 0 || i >= len(arr) {
					return nil, false
				}
				cur = arr[i]
			}
		}
	}
	return cur, true
}

type token struct {
	key string
	idx *int
}

func parsePath(p string) []token {
	parts := strings.Split(p, ".")
	var toks []token
	for _, part := range parts {
		// handle name[index]
		name := part
		idx := (*int)(nil)
		if i := strings.Index(part, "["); i != -1 && strings.HasSuffix(part, "]") {
			name = part[:i]
			indexStr := part[i+1:len(part)-1]
			if indexStr != "" {
				iv, err := strconv.Atoi(indexStr)
				if err == nil {
					idx = &iv
				}
			}
		}
		toks = append(toks, token{key: name, idx: idx})
	}
	return toks
}

// StringAt returns a string value at path, if present.
func StringAt(m map[string]any, path string) (string, bool) {
	v, ok := Get(m, path)
	if !ok { return "", false }
	return asPrintable(v), true
}

// StringSliceAt tries to return []string at path, converting scalar to single-element slice.
func StringSliceAt(m map[string]any, path string) ([]string, bool) {
	v, ok := Get(m, path)
	if !ok { return nil, false }
	return toStringSlice(v)
}

func asPrintable(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case fmt.Stringer:
		return t.String()
	default:
		return fmt.Sprintf("%v", v)
	}
}
