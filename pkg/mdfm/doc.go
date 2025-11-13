// Package mdfm provides utilities to scan directories for Markdown files
// and parse their frontmatter (YAML or TOML). It offers a small query system
// (predicates) so you can filter, sort, and analyze documents in your own Go
// programs or via the CLI in cmd/mdfm.
//
// Quick start:
//   docs, _ := mdfm.Scan(context.Background(), ".", mdfm.ScanOptions{})
//   pred := mdfm.Eq("author", "Alice", mdfm.CaseInsensitive(false))
//   filtered := mdfm.Filter(docs, pred)
//
package mdfm
