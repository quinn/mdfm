package mdfm

import (
	"regexp"
	"strings"
)

// Predicate evaluates a document.
type Predicate func(*Document) bool

// And combines predicates (logical AND); if none provided, returns a predicate that always returns true.
func And(preds ...Predicate) Predicate {
	return func(d *Document) bool {
		for _, p := range preds {
			if p == nil { continue }
			if !p(d) { return false }
		}
		return true
	}
}

// Or combines predicates (logical OR). If none provided returns true.
func Or(preds ...Predicate) Predicate {
	return func(d *Document) bool {
		if len(preds) == 0 { return true }
		for _, p := range preds {
			if p == nil { continue }
			if p(d) { return true }
		}
		return false
	}
}

// Not negates a predicate.
func Not(p Predicate) Predicate { return func(d *Document) bool { return p == nil || !p(d) } }

type options struct{ insensitive bool }

// Option configures predicate behavior.
type Option func(*options)

func applyOptions(opts ...Option) options {
    o := options{}
    for _, fn := range opts {
        if fn != nil { fn(&o) }
    }
    return o
}

// CaseInsensitive configures string matching to be case-insensitive.
func CaseInsensitive(b bool) Option { return func(o *options) { o.insensitive = b } }

// Eq field == value (strings w/ optional case-insensitive, numeric/bool/time aware).
func Eq(field, value string, opts ...Option) Predicate {
    return func(d *Document) bool {
        opt := applyOptions(opts...)
        if field == "path" || field == "file" {
            return anyEq(d.Path, value, opt.insensitive)
        }
        v, ok := Get(d.Frontmatter, field)
        if !ok { return false }
        return anyEq(v, value, opt.insensitive)
    }
}

// Neq field != value
func Neq(field, value string, opts ...Option) Predicate {
    return func(d *Document) bool { return !Eq(field, value, opts...)(d) }
}

// Contains substring anywhere in value (scalar or any element of array).
func Contains(field, substr string, opts ...Option) Predicate {
    substr = strings.TrimSpace(substr)
    return func(d *Document) bool {
        opt := applyOptions(opts...)
        var v any
        if field == "path" || field == "file" {
            v = d.Path
        } else {
            vv, ok := Get(d.Frontmatter, field)
            if !ok { return false }
            v = vv
        }
        return contains(v, substr, opt.insensitive)
    }
}

// In membership: field in {values...}
func In(field string, values []string, opts ...Option) Predicate {
    return func(d *Document) bool {
        opt := applyOptions(opts...)
        var v any
        if field == "path" || field == "file" {
            v = d.Path
        } else {
            vv, ok := Get(d.Frontmatter, field)
            if !ok { return false }
            v = vv
        }
        return inSet(v, values, opt.insensitive)
    }
}

// Exists returns true if the field path is present.
func Exists(field string) Predicate {
	return func(d *Document) bool {
		if field == "path" || field == "file" { return true }
		_, ok := Get(d.Frontmatter, field)
		return ok
	}
}

// GreaterThan returns a predicate that matches documents where field > value.
// It compares numbers, dates, and booleans when possible; otherwise it falls back to string comparison.
func GreaterThan(field, value string, opts ...Option) Predicate {
    return func(d *Document) bool {
        opt := applyOptions(opts...)
        var v any
        if field == "path" || field == "file" {
            v = d.Path
        } else {
            vv, ok := Get(d.Frontmatter, field)
            if !ok { return false }
            v = vv
        }
        return cmpValues(v, value, opt.insensitive) > 0
    }
}

// GreaterOrEqual returns a predicate that matches documents where field >= value.
// It compares numbers, dates, and booleans when possible; otherwise it falls back to string comparison.
func GreaterOrEqual(field, value string, opts ...Option) Predicate {
    return func(d *Document) bool { o := applyOptions(opts...); return cmpValues(fieldValue(d, field), value, o.insensitive) >= 0 }
}

// LessThan returns a predicate that matches documents where field < value.
// It compares numbers, dates, and booleans when possible; otherwise it falls back to string comparison.
func LessThan(field, value string, opts ...Option) Predicate {
    return func(d *Document) bool { o := applyOptions(opts...); return cmpValues(fieldValue(d, field), value, o.insensitive) < 0 }
}

// LessOrEqual returns a predicate that matches documents where field <= value.
// It compares numbers, dates, and booleans when possible; otherwise it falls back to string comparison.
func LessOrEqual(field, value string, opts ...Option) Predicate {
    return func(d *Document) bool { o := applyOptions(opts...); return cmpValues(fieldValue(d, field), value, o.insensitive) <= 0 }
}

// Regex field matches the provided compiled regex.
func Regex(field string, re *regexp.Regexp) Predicate {
	return func(d *Document) bool {
		var v any
		if field == "path" || field == "file" {
			v = d.Path
		} else {
			vv, ok := Get(d.Frontmatter, field)
			if !ok { return false }
			v = vv
		}
		return regexMatch(re, v)
	}
}

// Filter returns docs for which p(doc) is true. If p is nil, returns docs unchanged.
func Filter(docs []*Document, p Predicate) []*Document {
	if p == nil { return docs }
	res := make([]*Document, 0, len(docs))
	for _, d := range docs {
		if p(d) { res = append(res, d) }
	}
	return res
}

func fieldValue(d *Document, field string) any {
	if field == "path" || field == "file" { return d.Path }
	v, ok := Get(d.Frontmatter, field)
	if !ok { return "" }
	return v
}
