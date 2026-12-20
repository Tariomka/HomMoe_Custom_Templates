package template_description_entity

// DescriptionBlocks is the structured template description the lobby renders
// (the root `descBlocks` object).
type DescriptionBlocks struct {
	Blocks []DescriptionBlock `json:"blocks"`
}
