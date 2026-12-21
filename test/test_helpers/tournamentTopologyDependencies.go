package test_helpers

import (
	"github.com/Tariomka/hommoe_custom_templates/internal/services/template_generator/providers/topology/base"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/template_generator/providers/topology/tournament_variant"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services/zone_service_interfaces"
)

// NewTournamentTopologyDependencies builds the collaborators
// NewTournamentTopologyService takes, in the order it declares them, so it can
// be spread directly into the call:
//
//	topology.NewTournamentTopologyService(test_helpers.NewTournamentTopologyDependencies())
func NewTournamentTopologyDependencies() (
	zone_service_interfaces.IZoneFactory,
	zone_service_interfaces.IRoadFactory,
	zone_service_interfaces.IZoneLabelProvider,
	base.ITopologyConnectionService,
	tournament_variant.IClusterService) {
	zoneFactory, roadFactory, zoneLabelProvider, connectionService := NewZoneFactories()
	return zoneFactory,
		roadFactory,
		zoneLabelProvider,
		connectionService,
		tournament_variant.NewBalancedClusterService(zoneFactory, roadFactory, zoneLabelProvider, connectionService)
}
