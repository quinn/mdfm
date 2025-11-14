# mdfm — Markdown Frontmatter Search (CLI + Go library)

`mdfm` is a small Go library and CLI that scans a directory tree for Markdown files and makes them searchable/filterable based on **frontmatter** (YAML or TOML).
It’s designed to be embedded into other Go projects _and_ used directly as a command-line tool.

## Features

- Recursively scan directories for `.md`, `.markdown`, and `.mdx`.
- Parse **YAML (`---`)** and **TOML (`+++`)** frontmatter into `map[string]any`.
- Query by frontmatter using composable predicates:
  - Equality / inequality (`--eq`, `--neq`)
  - Contains substring (`--contains`)
  - Set membership (`--in`)
  - Numeric and date comparison (`--gt`, `--gte`, `--lt`, `--lte`)
  - Regex match (`--regex`)
  - Existence (`--exists`)
- Dot-path access to nested fields (e.g. `author.name`, `tags[0]`).
- Output results as **table**, **json**, **ndjson**, or just **paths**.
- Sort and limit: `--sort title`, `--sort -date`, `--limit 20`.
- Skip typical junk dirs by default: `.git,node_modules,vendor,.cache`.
- Library API you can import: `mdfm/pkg/mdfm`.

## Install (CLI)

```bash
go install go.quinn.io/mdfm/cmd/mdfm@latest
# or build locally
go build -o mdfm ./cmd/mdfm
```

> Requires Go 1.22+.

## Quick examples

```bash
# Find all notes tagged "go"
mdfm --root ./notes --eq tags=go --fields path,title --format table

# Files where author is Alice AND status is "draft"
mdfm --root ./notes --eq author=Alice --eq status=draft --format paths

# Any file that mentions "kubernetes" in tags or topic (case-insensitive)
mdfm --root ./notes --contains tags=kubernetes --contains topic=kubernetes -i

# All posts since 2024-01-01
mdfm --root ./site/content --gte date=2024-01-01 --fields path,date,title

# Regex on categories (any element that matches)
mdfm --root ./notes --regex categories='^infra-'
```

## Field paths

Use **dot notation** and optional array indexes:

- `title`
- `author.name`
- `tags[0]`
- `nested.list[2].name`

If the field is an array and you use `--eq key=value`, the comparison succeeds if **any** element equals the value. `--contains` checks substring on each string element.

## Output formats

- `table` (default): human-friendly table. Complex values are JSON encoded.
- `json`: a JSON array of objects with the requested `--fields`.
- `ndjson`: a stream of JSON objects, one per line.
- `paths`: just the file paths.

## Library usage

```go
import (
    "context"
    "fmt"
    "mdfm/pkg/mdfm"
)

func main() {
    docs, err := mdfm.Scan(context.Background(), "./notes", mdfm.ScanOptions{})
    if err != nil {
        panic(err)
    }

    // Build a predicate (author == "Alice" AND tag contains "go")
    pred := mdfm.And(
        mdfm.Eq("author", "Alice", mdfm.CaseInsensitive(false)),
        mdfm.Contains("tags", "go", mdfm.CaseInsensitive(true)),
    )

    filtered := mdfm.Filter(docs, pred)
    mdfm.SortBy(filtered, "date", false /*desc*/, mdfm.CaseInsensitive(false))

    for _, d := range filtered {
        title, _ := mdfm.StringAt(d.Frontmatter, "title")
        fmt.Println(d.Path, title)
    }
}
```

## Supported frontmatter

- YAML delimited by `---` (most common)
- TOML delimited by `+++` (common in Hugo)

> JSON frontmatter is not common and not supported out-of-the-box in this first release. If you need it, see `pkg/mdfm/frontmatter.go` to add another decoder.

## Notes on symlinks & hidden files

- Hidden files/dirs (dotfiles) are excluded by default. Use `--include-hidden` to include them.
- Directory symlinks are not followed (to avoid cycles). Symlinked **files** are processed.

## CLI usage

```
mdfm [flags]

Flags:
  --root string             root directory to scan (default ".")
  --ext string              comma-list of file extensions (default ".md,.markdown,.mdx")
  --skip-dirs string        comma-list of directories to skip (default ".git,node_modules,vendor,.cache")
  --include-hidden          include dotfiles and dot-directories
  --eq key=val              equality filter (repeatable)
  --neq key=val             inequality filter (repeatable)
  --contains key=substr     substring match (repeatable)
  --in key=v1,v2            membership (repeatable)
  --gt key=val              greater-than (numeric/date) (repeatable)
  --gte key=val             greater-or-equal (numeric/date) (repeatable)
  --lt key=val              less-than (numeric/date) (repeatable)
  --lte key=val             less-or-equal (numeric/date) (repeatable)
  --regex key=pattern       regular expression (repeatable)
  --exists key              field exists (repeatable)
  --fields string           comma-list of fields to print (default "path,title")
  --format string           one of: table,json,ndjson,paths (default "table")
  --sort string             sort by a field, prefix with '-' for descending
  --limit int               max number of results (0 = unlimited)
  -i, --ignore-case         case-insensitive string matching
  -h, --help
```

## Project layout

```
.
├── cmd/
│   └── mdfm/
│       └── main.go          # CLI entrypoint
├── pkg/
│   └── mdfm/
│       ├── doc.go           # package docs
│       ├── scan.go          # directory scanning
│       ├── frontmatter.go   # YAML/TOML frontmatter decode
│       ├── path.go          # dot-path and index navigation
│       ├── query.go         # predicates & filtering
│       ├── sort.go          # sorting
│       └── util.go          # value helpers
├── go.mod
├── LICENSE
└── README.md
```

## License

MIT
