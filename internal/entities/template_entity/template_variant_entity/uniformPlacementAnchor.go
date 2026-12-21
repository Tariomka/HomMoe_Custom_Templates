package template_variant_entity

// UniformPlacementAnchor is a weighted reference point for a main object placed with
// the "Uniform" placement (Jebus Cross). The only observed `type` is "Zone".
type UniformPlacementAnchor struct {
	Type     string  `json:"type"`
	Weight   float64 `json:"weight"`
	ZoneName string  `json:"zoneName"`
}
