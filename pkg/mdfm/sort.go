package mdfm

// SortBy sorts docs in-place by frontmatter field (or 'path').
// desc = true for descending. Options control string ordering (e.g., CaseInsensitive).
func SortBy(docs []*Document, field string, desc bool, opts ...Option) {
    o := applyOptions(opts...)
    sortBy(docs, field, desc, o.insensitive)
}
