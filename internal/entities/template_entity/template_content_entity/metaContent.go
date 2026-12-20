package template_content_entity

// MetaContent is a template-defined meta object: a named, valued roster that content
// pools and mandatory content reference by `name` as if it were an object SID
// (Exodus, Jebus Cross).
type MetaContent struct {
	Name    string            `json:"name"`
	Value   int               `json:"value"`
	Content []WeightedContent `json:"content"`
}
