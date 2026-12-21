package topology

import (
	"math/rand/v2"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/geometry_helpers"
	"github.com/Tariomka/hommoe_custom_templates/internal/models"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/template_generator/providers/topology/base"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services/zone_service_interfaces"
)

type RandomTopologyService struct {
	PositionedTopologyBuilder
}

func NewRandomTopologyService(
	zoneFactory zone_service_interfaces.IZoneFactory,
	roadFactory zone_service_interfaces.IRoadFactory,
	zoneLabelProvider zone_service_interfaces.IZoneLabelProvider,
	connectionService base.ITopologyConnectionService) *RandomTopologyService {
	return &RandomTopologyService{
		PositionedTopologyBuilder: *NewPositionedTopologyBuilder(
			zoneFactory, roadFactory, zoneLabelProvider, connectionService),
	}
}

func (this *RandomTopologyService) CreateTopologyVariant(
	configuration config.GeneratorConfig,
	playerLabels []string,
	neutralZones neutral_zone.Plans,
	tuning models.GenerationTuning,
	holdCityNeutralLabel string) template_model.Variant {
	return this.BuildVariant(
		configuration, playerLabels, neutralZones, tuning, holdCityNeutralLabel, this.createRandomLayout, nil)
}

// createRandomLayout scatters all zones uniformly over the map and connects
// them through a Delaunay triangulation of the random positions.
func (this *RandomTopologyService) createRandomLayout(
	playerLabels []string,
	neutralZones neutral_zone.Plans) ([]string, models.Positions, []models.ConnectionIndexes) {
	neutralLabels := make([]string, len(neutralZones))
	for i, nz := range neutralZones {
		neutralLabels[i] = nz.Label
	}
	allLabels := append(append([]string{}, playerLabels...), neutralLabels...)
	labelCount := len(allLabels)
	rand.Shuffle(labelCount, func(i, j int) { allLabels[i], allLabels[j] = allLabels[j], allLabels[i] })
	var positions models.Positions
	for range labelCount {
		positions.Add(data.NewVec2(rand.Float64()*0.9+0.05, rand.Float64()*0.9+0.05))
	}
	pairs := geometry_helpers.CreateDelaunayTriangulation(positions)
	return allLabels, positions, pairs
}
