package mdfm

// SortBy sorts docs in-place by frontmatter field (or 'path').
// desc = true for descending. Case-insensitive controls string ordering.
func SortBy(docs []*Document, field string, desc bool, insensitive options) {
	sortBy(docs, field, desc, insensitive.insensitive)
}
