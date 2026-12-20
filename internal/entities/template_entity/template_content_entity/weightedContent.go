package template_content_entity

// WeightedContent is a sid + weight pair used inside MandatoryContentItem.Content,
// ContentLimit.Content and MetaContent.Content rosters, optionally scoped to one
// variant index (Sand Clover, Exodus, Jebus Cross).
type WeightedContent struct {
	SID     string `json:"sid"`
	Variant *int   `json:"variant,omitempty"`
	Weight  int    `json:"weight"`
}
