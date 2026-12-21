package template_content_entity

// ContentPool is a placeholder for the `contentPools` array entries.
// Most bundled example templates declare this as an empty array; "Exodus" and
// "Jebus Cross" define their own pools as `name` + `groups[]` (`weight`, `content[]`
// of sid + weight). The inner shape is preserved as a free-form JSON object so those
// and unknown future entries decode.
type ContentPool map[string]any
