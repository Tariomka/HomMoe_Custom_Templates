package template_variant_entity

// River controls river generation for a variant.
type River struct {
	CreateRiverSystem bool `json:"createRiverSystem"`
	TributarySpacing  int  `json:"tributarySpacing"`
}
