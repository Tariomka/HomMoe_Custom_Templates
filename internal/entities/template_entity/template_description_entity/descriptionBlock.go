package template_description_entity

// DescriptionBlock is one row of the lobby description.
// Observed `type` values: "text", "text_count", "spacer", "win_con", "size", "players",
// "difficulty", "time", "tags", "dates". `p` holds the block's localisation keys and
// values in a type-dependent order; "spacer" carries none.
type DescriptionBlock struct {
	Type       string   `json:"type"`
	Parameters []string `json:"p,omitempty"`
}
