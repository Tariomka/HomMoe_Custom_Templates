package test_helpers

import (
	"github.com/Tariomka/hommoe_custom_templates/internal/services/template_generator/providers/topology/base"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services/zone_service_interfaces"
)

// NewZoneFactories builds the collaborators that every topology service
// constructor takes. The results match those parameter lists exactly, so it can
// be spread directly into a constructor call:
//
//	topology.NewGeometricHubTopologyService(test_helpers.NewZoneFactories())
func NewZoneFactories() (
	zone_service_interfaces.IZoneFactory,
	zone_service_interfaces.IRoadFactory,
	zone_service_interfaces.IZoneLabelProvider,
	base.ITopologyConnectionService) {
	roadFactory := zone_services.NewRoadFactory()
	zoneLabelProvider := zone_services.NewZoneLabelProvider()
	return zone_services.NewZoneFactory(zone_services.NewCastleFactory(), roadFactory),
		roadFactory,
		zoneLabelProvider,
		base.NewTopologyConnectionService(zoneLabelProvider)
}
