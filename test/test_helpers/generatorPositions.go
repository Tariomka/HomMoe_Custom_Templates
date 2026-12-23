package test_helpers

import (
	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model"
)

// GeneratorPositions collects the generator position of every stamped zone by zone name.
func GeneratorPositions(zones []template_model.Zone) map[string]data.Vec2[float64] {
	positions := make(map[string]data.Vec2[float64], len(zones))
	for _, zone := range zones {
		if zone.GeneratorPosition != nil {
			positions[zone.Name] = *zone.GeneratorPosition
		}
	}

	return positions
}
