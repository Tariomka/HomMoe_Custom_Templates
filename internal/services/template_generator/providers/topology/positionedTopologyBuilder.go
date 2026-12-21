package topology

import (
	"fmt"
	"slices"

	"github.com/Tariomka/hommoe_custom_templates/internal/common/common_connections"
	"github.com/Tariomka/hommoe_custom_templates/internal/common/constants"
	"github.com/Tariomka/hommoe_custom_templates/internal/models"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/builders/variant_content"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/template_generator/providers/topology/base"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services/zone_service_interfaces"
)

type PositionedTopologyBuilder struct {
	base.TopologyBase
}

func NewPositionedTopologyBuilder(
	zoneFactory zone_service_interfaces.IZoneFactory,
	roadFactory zone_service_interfaces.IRoadFactory,
	zoneLabelProvider zone_service_interfaces.IZoneLabelProvider,
	connectionService base.ITopologyConnectionService) *PositionedTopologyBuilder {
	return &PositionedTopologyBuilder{
		TopologyBase: base.NewTopologyBase(zoneFactory, roadFactory, zoneLabelProvider, connectionService),
	}
}

func (this *PositionedTopologyBuilder) BuildVariant(
	configuration config.GeneratorConfig,
	playerLabels []string,
	neutralZones neutral_zone.Plans,
	tuning models.GenerationTuning,
	holdCityNeutralLabel string,
	buildLayout PositionedTopologyLayoutBuilder,
	decorateZones PositionedTopologyZoneDecorator) template_model.Variant {
	isIsolated := configuration.NoDirectPlayerConnections && len(playerLabels) > 1
	allLabels, positions, pairs := buildLayout(playerLabels, neutralZones)
	connectionNames := this.createConnectionNames(playerLabels, allLabels, pairs, isIsolated)

	zones := this.createZones(
		configuration, playerLabels, allLabels, tuning, neutralZones, holdCityNeutralLabel, connectionNames)
	for index := range zones {
		position := positions[index]
		zones[index].GeneratorPosition = &position
	}
	if decorateZones != nil {
		decorateZones(zones, allLabels, playerLabels, neutralZones)
	}

	connections := this.createConnections(
		playerLabels, allLabels, tuning, isIsolated, neutralZones, connectionNames, pairs)
	if configuration.RandomPortals {
		connections = append(connections,
			this.CreateRandomPortalConnections(
				playerLabels, allLabels, tuning, configuration.MaxPortalConnections, neutralZones)...)
	}
	if isIsolated {
		connections = append(connections,
			this.CreateMissingPlayerConnections(
				playerLabels, zones, connections, tuning, configuration.GenerateRoads)...)
	}
	connections = append(connections,
		this.CreateMissingConnections(
			playerLabels, allLabels, positions, zones, connections,
			tuning, neutralZones, configuration.GenerateRoads)...)
	return this.CreateVariant(playerLabels, allLabels[0], len(allLabels), zones, connections)
}

func (this *PositionedTopologyBuilder) createConnectionNames(
	playerLabels, allLabels []string,
	pairs []models.ConnectionIndexes,
	isIsolated bool) map[int][]string {
	connectionNamesByZone := make(map[int][]string, len(allLabels))
	for _, pair := range pairs {
		indexA, indexB := pair.X, pair.Y
		labelFrom := allLabels[indexA]
		labelTo := allLabels[indexB]
		if isIsolated && slices.Contains(playerLabels, labelFrom) && slices.Contains(playerLabels, labelTo) {
			continue
		}

		connectionName := constants.GetRandomConnectionNameFor(labelFrom, labelTo)
		connectionNamesByZone[indexA] = append(connectionNamesByZone[indexA], connectionName)
		connectionNamesByZone[indexB] = append(connectionNamesByZone[indexB], connectionName)
	}

	return connectionNamesByZone
}

func (this *PositionedTopologyBuilder) createZones(
	configuration config.GeneratorConfig,
	playerLabels, allLabels []string,
	tuning models.GenerationTuning,
	neutralZones neutral_zone.Plans,
	holdCityNeutralLabel string,
	connectionNames map[int][]string) []template_model.Zone {
	var zones []template_model.Zone
	for index, label := range allLabels {
		zoneConnectionNames := connectionNames[index]
		playerIndex := slices.Index(playerLabels, label)
		zones = append(zones, this.CreateClusterZone(
			configuration, label, zoneConnectionNames, playerIndex, playerIndex >= 0,
			label == holdCityNeutralLabel, tuning, neutralZones))
	}
	return zones
}

func (this *PositionedTopologyBuilder) createConnections(
	playerLabels, allLabels []string,
	tuning models.GenerationTuning,
	isIsolated bool,
	neutralZones neutral_zone.Plans,
	connectionNames map[int][]string,
	pairs []models.ConnectionIndexes) []template_model.Connection {
	nameLookup := make(map[int]int, len(allLabels))

	var connections []template_model.Connection
	for _, pair := range pairs {
		indexA, indexB := pair.X, pair.Y
		labelFrom := allLabels[indexA]
		labelTo := allLabels[indexB]
		if isIsolated && slices.Contains(playerLabels, labelFrom) && slices.Contains(playerLabels, labelTo) {
			continue
		}
		connectionName := connectionNames[indexA][nameLookup[indexA]]
		zoneNameFrom := this.ZoneLabelProvider.CreateZoneName(labelFrom, playerLabels)
		nameLookup[indexA]++
		nameLookup[indexB]++

		connections = append(connections, variant_content.NewConnectionBuilder().
			WithName(connectionName).
			WithFrom(zoneNameFrom).
			WithTo(this.ZoneLabelProvider.CreateZoneName(labelTo, playerLabels)).
			WithConnectionTypeDirect().
			WithGuardZone(zoneNameFrom).
			WithSimTurnSquad().
			WithGuardValue(this.GetBorderGuardValue(labelFrom, labelTo, playerLabels, neutralZones, tuning)).
			WithGuardWeeklyIncrement(common_connections.GetGuardWeeklyIncrements().Standard).
			WithGuardMatchGroup(fmt.Sprintf("rnd_guard_%s_%s", labelFrom, labelTo)).
			Build())
	}
	return connections
}
