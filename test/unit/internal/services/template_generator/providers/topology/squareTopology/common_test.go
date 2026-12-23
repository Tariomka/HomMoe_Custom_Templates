package squareTopology_test

import (
	"strings"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model"
)

// zoneNameSet returns the set of zone names present in the variant.
func zoneNameSet(variant template_model.Variant) map[string]bool {
	names := make(map[string]bool, len(variant.Zones))
	for _, zone := range variant.Zones {
		names[zone.Name] = true
	}
	return names
}

// danglingConnectionNames returns the names of connections whose endpoints do
// not both exist as zones in the variant.
func danglingConnectionNames(variant template_model.Variant) []string {
	names := zoneNameSet(variant)
	var dangling []string
	for _, connection := range variant.Connections {
		if !names[connection.From] || !names[connection.To] {
			dangling = append(dangling, connection.Name)
		}
	}
	return dangling
}

// zonesWithoutValidPosition returns the names of zones whose generator position
// is missing or falls outside the normalized [0,1]x[0,1] layout square.
func zonesWithoutValidPosition(variant template_model.Variant) []string {
	var invalid []string
	for _, zone := range variant.Zones {
		if zone.GeneratorPosition == nil {
			invalid = append(invalid, zone.Name)
			continue
		}
		positionX, positionY := zone.GeneratorPosition.X, zone.GeneratorPosition.Y
		if positionX < 0 || positionX > 1 || positionY < 0 || positionY > 1 {
			invalid = append(invalid, zone.Name)
		}
	}
	return invalid
}

// countPortalConnections counts the connections of type Portal.
func countPortalConnections(variant template_model.Variant) int {
	count := 0
	for _, connection := range variant.Connections {
		if connection.ConnectionType == "Portal" {
			count++
		}
	}
	return count
}

// directSpawnToSpawnNames returns the names of Direct connections with the
// given name prefix that join two spawn zones.
func directSpawnToSpawnNames(variant template_model.Variant, prefix string) []string {
	var names []string
	for _, connection := range variant.Connections {
		if connection.ConnectionType != "Direct" || !strings.HasPrefix(connection.Name, prefix) {
			continue
		}
		if strings.HasPrefix(connection.From, "Spawn-") && strings.HasPrefix(connection.To, "Spawn-") {
			names = append(names, connection.Name)
		}
	}
	return names
}

// interiorZonesWithoutNearestSpoke treats the first perimeterCount zones as the
// square's outline and returns every later zone that is not connected to the
// outline zone nearest to it (smallest squared distance, first one on a tie).
func interiorZonesWithoutNearestSpoke(variant template_model.Variant, perimeterCount int) []string {
	connected := map[[2]string]bool{}
	for _, connection := range variant.Connections {
		connected[[2]string{connection.From, connection.To}] = true
		connected[[2]string{connection.To, connection.From}] = true
	}

	var missing []string
	for _, interior := range variant.Zones[perimeterCount:] {
		nearest, nearestDistance := "", 0.0
		for _, outline := range variant.Zones[:perimeterCount] {
			deltaX := interior.GeneratorPosition.X - outline.GeneratorPosition.X
			deltaY := interior.GeneratorPosition.Y - outline.GeneratorPosition.Y
			distance := deltaX*deltaX + deltaY*deltaY
			if nearest == "" || distance < nearestDistance {
				nearest, nearestDistance = outline.Name, distance
			}
		}
		if !connected[[2]string{interior.Name, nearest}] {
			missing = append(missing, interior.Name+" -> "+nearest)
		}
	}
	return missing
}
