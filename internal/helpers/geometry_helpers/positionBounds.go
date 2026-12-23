package geometry_helpers

import "github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"

func GetPositionBounds(positions []data.Vec2[float64]) (minimumPosition, maximumPosition data.Vec2[float64]) {
	minimumPosition = positions[0]
	maximumPosition = positions[0]
	for _, position := range positions[1:] {
		minimumPosition = minimumPosition.Min(position)
		maximumPosition = maximumPosition.Max(position)
	}
	return minimumPosition, maximumPosition
}
