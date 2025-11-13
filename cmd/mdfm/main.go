package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"go.quinn.io/mdfm/pkg/mdfm"
)

type multiKV []string

func (m *multiKV) String() string { return strings.Join(*m, ",") }
func (m *multiKV) Set(v string) error {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	*m = append(*m, v)
	return nil
}

type multiKey []string

func (m *multiKey) String() string { return strings.Join(*m, ",") }
func (m *multiKey) Set(v string) error {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	*m = append(*m, v)
	return nil
}

func main() {
	var (
		root          = flag.String("root", ".", "root directory to scan")
		ext           = flag.String("ext", ".md,.markdown,.mdx", "comma-list of file extensions")
		skip          = flag.String("skip-dirs", ".git,node_modules,vendor,.cache", "comma-list of directories to skip")
		includeHidden = flag.Bool("include-hidden", false, "include dotfiles and dot-directories")

		format     = flag.String("format", "table", "one of: table,json,ndjson,paths")
		fields     = flag.String("fields", "path,title", "comma-list of fields to print")
		sortField  = flag.String("sort", "", "sort by a field, prefix with '-' for descending")
		limit      = flag.Int("limit", 0, "max number of results (0 = unlimited)")
		ignoreCase = flag.Bool("ignore-case", false, "case-insensitive string matching")

		eqFlags       multiKV
		neqFlags      multiKV
		containsFlags multiKV
		inFlags       multiKV
		gtFlags       multiKV
		gteFlags      multiKV
		ltFlags       multiKV
		lteFlags      multiKV
		regexFlags    multiKV
		existsFlags   multiKey
	)
	flag.Var(&eqFlags, "eq", "equality filter (repeatable), e.g. --eq key=value")
	flag.Var(&neqFlags, "neq", "inequality filter (repeatable), e.g. --neq key=value")
	flag.Var(&containsFlags, "contains", "substring filter (repeatable), e.g. --contains key=sub")
	flag.Var(&inFlags, "in", "membership filter (repeatable), e.g. --in key=v1,v2")
	flag.Var(&gtFlags, "gt", "greater-than (repeatable), e.g. --gt date=2024-01-01")
	flag.Var(&gteFlags, "gte", "greater-or-equal (repeatable)")
	flag.Var(&ltFlags, "lt", "less-than (repeatable)")
	flag.Var(&lteFlags, "lte", "less-or-equal (repeatable)")
	flag.Var(&regexFlags, "regex", "regular expression (repeatable), e.g. --regex title='^post-'")
	flag.Var(&existsFlags, "exists", "field path exists (repeatable), e.g. --exists draft")
	flag.Parse()

	opts := mdfm.ScanOptions{
		Extensions:     splitComma(*ext),
		IncludeHidden:  *includeHidden,
		SkipDirs:       splitComma(*skip),
		FollowSymlinks: true, // follow symlink files
	}
	docs, err := mdfm.Scan(context.Background(), *root, opts)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(os.Stderr, "scan error:", err)
		// continue with what we have
	}

	preds := make([]mdfm.Predicate, 0, 16)
	opt := mdfm.CaseInsensitive(*ignoreCase)

	for _, s := range eqFlags {
		k, v, ok := splitKV(s)
		if !ok {
			warnBad("eq", s)
			continue
		}
		preds = append(preds, mdfm.Eq(k, v, opt))
	}
	for _, s := range neqFlags {
		k, v, ok := splitKV(s)
		if !ok {
			warnBad("neq", s)
			continue
		}
		preds = append(preds, mdfm.Neq(k, v, opt))
	}
	for _, s := range containsFlags {
		k, v, ok := splitKV(s)
		if !ok {
			warnBad("contains", s)
			continue
		}
		preds = append(preds, mdfm.Contains(k, v, opt))
	}
	for _, s := range inFlags {
		k, v, ok := splitKV(s)
		if !ok {
			warnBad("in", s)
			continue
		}
		vals := splitComma(v)
		preds = append(preds, mdfm.In(k, vals, opt))
	}
	for _, s := range gtFlags {
		k, v, ok := splitKV(s)
		if !ok {
			warnBad("gt", s)
			continue
		}
		preds = append(preds, mdfm.GreaterThan(k, v, opt))
	}
	for _, s := range gteFlags {
		k, v, ok := splitKV(s)
		if !ok {
			warnBad("gte", s)
			continue
		}
		preds = append(preds, mdfm.GreaterOrEqual(k, v, opt))
	}
	for _, s := range ltFlags {
		k, v, ok := splitKV(s)
		if !ok {
			warnBad("lt", s)
			continue
		}
		preds = append(preds, mdfm.LessThan(k, v, opt))
	}
	for _, s := range lteFlags {
		k, v, ok := splitKV(s)
		if !ok {
			warnBad("lte", s)
			continue
		}
		preds = append(preds, mdfm.LessOrEqual(k, v, opt))
	}
	for _, s := range regexFlags {
		k, v, ok := splitKV(s)
		if !ok {
			warnBad("regex", s)
			continue
		}
		re, err := regexp.Compile(v)
		if err != nil {
			fmt.Fprintln(os.Stderr, "invalid regex:", v, "-", err)
			continue
		}
		preds = append(preds, mdfm.Regex(k, re))
	}
	for _, k := range existsFlags {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		preds = append(preds, mdfm.Exists(k))
	}

	filtered := mdfm.Filter(docs, mdfm.And(preds...))

	// Sorting
	if *sortField != "" {
		field := *sortField
		desc := false
		if strings.HasPrefix(field, "-") {
			desc = true
			field = strings.TrimPrefix(field, "-")
		}
		mdfm.SortBy(filtered, field, desc, opt)
	} else {
		// Stable default: by path
		sort.SliceStable(filtered, func(i, j int) bool { return filtered[i].Path < filtered[j].Path })
	}

	if *limit > 0 && len(filtered) > *limit {
		filtered = filtered[:*limit]
	}

	switch strings.ToLower(*format) {
	case "paths":
		for _, d := range filtered {
			fmt.Println(d.Path)
		}
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		arr := make([]map[string]any, 0, len(filtered))
		flds := selectFields(*fields)
		for _, d := range filtered {
			arr = append(arr, collect(d, flds))
		}
		enc.Encode(arr)
	case "ndjson":
		enc := json.NewEncoder(os.Stdout)
		flds := selectFields(*fields)
		for _, d := range filtered {
			enc.Encode(collect(d, flds))
		}
	case "table", "":
		printTable(filtered, *fields)
	default:
		fmt.Fprintln(os.Stderr, "unknown format:", *format)
		os.Exit(2)
	}
}

func splitComma(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	res := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			res = append(res, p)
		} // incorrect? fix below
	}
	return res
}

func splitKV(s string) (key, value string, ok bool) {
	i := strings.Index(s, "=")
	if i == -1 {
		return "", "", false
	}
	return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+1:]), true
}

func selectFields(s string) []string {
	if strings.TrimSpace(s) == "" {
		return []string{"path"}
	}
	res := splitComma(s)
	if len(res) == 0 {
		return []string{"path"}
	}
	return res
}

func collect(d *mdfm.Document, fields []string) map[string]any {
	row := make(map[string]any, len(fields))
	for _, f := range fields {
		if f == "path" || f == "file" {
			row[f] = d.Path
			continue
		}
		if v, ok := mdfm.Get(d.Frontmatter, f); ok {
			row[f] = v
		} else {
			row[f] = nil
		}
	}
	return row
}

func printTable(docs []*mdfm.Document, fieldsStr string) {
	flds := selectFields(fieldsStr)
	w := tabwriter.NewWriter(os.Stdout, 2, 4, 2, ' ', 0)
	defer w.Flush()
	// header
	for i, f := range flds {
		if i > 0 {
			fmt.Fprint(w, "\t")
		}
		fmt.Fprint(w, strings.ToUpper(f))
	}
	fmt.Fprint(w, "\n")
	// rows
	for _, d := range docs {
		for i, f := range flds {
			if i > 0 {
				fmt.Fprint(w, "\t")
			}
			if f == "path" || f == "file" {
				fmt.Fprint(w, d.Path)
				continue
			}
			if v, ok := mdfm.Get(d.Frontmatter, f); ok {
				fmt.Fprint(w, mdfmStringify(v))
			} else {
				fmt.Fprint(w, "")
			}
		}
		fmt.Fprint(w, "\n")
	}
}

func mdfmStringify(v any) string {
	switch t := v.(type) {
	case string:
		return t
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}

func warnBad(kind, s string) {
	fmt.Fprintln(os.Stderr, "ignoring invalid", kind, "arg:", s)
}

// Provide a friendly version banner when `-h` is used with no args.
func init() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "mdfm — Markdown Frontmatter Search\n\n")
		fmt.Fprintf(os.Stderr, "Time: %s\n\n", time.Now().Format(time.RFC3339))
		fmt.Fprintf(os.Stderr, "Usage: mdfm [flags]\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.CommandLine.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  mdfm --root ./notes --eq tags=go --fields path,title --format table\n")
	}
}
