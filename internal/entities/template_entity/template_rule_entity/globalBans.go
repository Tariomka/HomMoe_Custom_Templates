package template_rule_entity

// GlobalBans declares globally banned content (items, magics, heroes, skills, units)
// at the template level.
type GlobalBans struct {
	Items  []string `json:"items,omitempty"`
	Magics []string `json:"magics,omitempty"`
	Heroes []string `json:"heroes,omitempty"`
	Skills []string `json:"skills,omitempty"`
	Units  []string `json:"units,omitempty"`
}
