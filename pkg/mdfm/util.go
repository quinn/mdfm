package mdfm

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// toStringSlice converts various scalar/array types to a slice of strings (best-effort).
func toStringSlice(v any) ([]string, bool) {
	switch t := v.(type) {
	case []string:
		return t, true
	case []any:
		res := make([]string, 0, len(t))
		for _, el := range t {
			res = append(res, fmt.Sprintf("%v", el))
		}
		return res, true
	case string:
		return []string{t}, true
	default:
		return []string{fmt.Sprintf("%v", v)}, true
	}
}

// stringify prepares values for table output. Arrays/maps are JSON-encoded.
func stringify(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case []byte:
		return string(t)
	case []any, map[string]any:
		b, _ := json.Marshal(t)
		return string(b)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// toFloat tries to convert numbers or numeric strings to float64.
func toFloat(v any) (float64, bool) {
	switch t := v.(type) {
	case int:
		return float64(t), true
	case int32:
		return float64(t), true
	case int64:
		return float64(t), true
	case uint:
		return float64(t), true
	case uint32:
		return float64(t), true
	case uint64:
		// beware overflow
		if t > math.MaxInt64 {
			return 0, false
		}
		return float64(t), true
	case float32:
		return float64(t), true
	case float64:
		return t, true
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(t), 64); err == nil {
			return f, true
		}
	}
	return 0, false
}

// toBool converts bool or "true"/"false" string to bool.
func toBool(v any) (bool, bool) {
	switch t := v.(type) {
	case bool:
		return t, true
	case string:
		s := strings.ToLower(strings.TrimSpace(t))
		if s == "true" {
			return true, true
		}
		if s == "false" {
			return false, true
		}
	}
	return false, false
}

// tryParseTime tries common date/time formats and returns time.Time.
func tryParseTime(s string) (time.Time, bool) {
	layouts := []string{
		time.RFC3339,
		"2006-01-02",
		"2006/01/02",
		"2006-01-02 15:04",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"02 Jan 2006",
		"Jan 2, 2006",
	}
	s = strings.TrimSpace(s)
	for _, l := range layouts {
		if tt, err := time.Parse(l, s); err == nil {
			return tt, true
		}
	}
	return time.Time{}, false
}

// cmpStrings compares two strings with optional case-insensitivity.
func cmpStrings(a, b string, insensitive bool) int {
	if insensitive {
		a = strings.ToLower(a)
		b = strings.ToLower(b)
	}
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

// cmpValues compares heterogeneous values for sorting or comparisons.
// It tries numeric, time, boolean, then falls back to string compare.
func cmpValues(a, b any, insensitive bool) int {
	if af, ok := toFloat(a); ok {
		if bf, ok := toFloat(b); ok {
			if af < bf {
				return -1
			}
			if af > bf {
				return 1
			}
			return 0
		}
	}
	if as, ok := a.(string); ok {
		if at, ok := tryParseTime(as); ok {
			if bs, ok := b.(string); ok {
				if bt, ok := tryParseTime(bs); ok {
					if at.Before(bt) {
						return -1
					}
					if at.After(bt) {
						return 1
					}
					return 0
				}
			}
		}
	}
	if ab, ok := toBool(a); ok {
		if bb, ok := toBool(b); ok {
			if !ab && bb {
				return -1
			}
			if ab && !bb {
				return 1
			}
			return 0
		}
	}
	return cmpStrings(stringify(a), stringify(b), insensitive)
}

// regexMatch checks if pattern matches s (already compiled).
func regexMatch(re *regexp.Regexp, v any) bool {
	switch vv := v.(type) {
	case string:
		return re.MatchString(vv)
	case []string:
		for _, s := range vv {
			if re.MatchString(s) {
				return true
			}
		}
		return false
	case []any:
		for _, el := range vv {
			if regexMatch(re, el) {
				return true
			}
		}
		return false
	default:
		return re.MatchString(stringify(v))
	}
}

// contains reports substring inclusion over string or []string.
func contains(v any, needle string, insensitive bool) bool {
	if arr, ok := v.([]string); ok {
		for _, s := range arr {
			if contains(s, needle, insensitive) {
				return true
			}
		}
		return false
	}
	s, ok := v.(string)
	if !ok {
		s = stringify(v)
	}
	if insensitive {
		s = strings.ToLower(s)
		needle = strings.ToLower(needle)
	}
	return strings.Contains(s, needle)
}

// anyEq reports equality (or presence) in scalars/slices.
func anyEq(v any, target any, insensitive bool) bool {
	if arr, ok := v.([]any); ok {
		for _, el := range arr {
			if anyEq(el, target, insensitive) {
				return true
			}
		}
		return false
	}
	if arrs, ok := v.([]string); ok {
		for _, el := range arrs {
			if anyEq(el, target, insensitive) {
				return true
			}
		}
		return false
	}
	// Try numeric compare
	if tf, ok := toFloat(target); ok {
		if vf, ok := toFloat(v); ok {
			return vf == tf
		}
	}
	// Try bool
	if tb, ok := toBool(target); ok {
		if vb, ok := toBool(v); ok {
			return vb == tb
		}
	}
	// Try time
	if ts, ok := target.(string); ok {
		if tt, ok := tryParseTime(ts); ok {
			if vs, ok := v.(string); ok {
				if vt, ok := tryParseTime(vs); ok {
					return vt.Equal(tt)
				}
			}
		}
	}
	as := stringify(v)
	bs := stringify(target)
	return cmpStrings(as, bs, insensitive) == 0
}

// inSet checks membership; supports scalar or []any/[]string fields.
func inSet(v any, targets []string, insensitive bool) bool {
	if arr, ok := v.([]any); ok {
		for _, el := range arr {
			if inSet(el, targets, insensitive) {
				return true
			}
		}
		return false
	}
	if arrs, ok := v.([]string); ok {
		for _, el := range arrs {
			for _, t := range targets {
				if anyEq(el, t, insensitive) {
					return true
				}
			}
		}
		return false
	}
	for _, t := range targets {
		if anyEq(v, t, insensitive) {
			return true
		}
	}
	return false
}

// sortBy is used by SortByAPI.
func sortBy(docs []*Document, field string, desc bool, insensitive bool) {
	sort.SliceStable(docs, func(i, j int) bool {
		var ai, aj any
		var ok bool
		if field == "path" || field == "file" {
			ai = docs[i].Path
			aj = docs[j].Path
			ok = true
		} else {
			ai, ok = Get(docs[i].Frontmatter, field)
			if !ok {
				ai = ""
			}
			aj, ok = Get(docs[j].Frontmatter, field)
			if !ok {
				aj = ""
			}
		}
		c := cmpValues(ai, aj, insensitive)
		if desc {
			return c > 0
		}
		return c < 0
	})
}
