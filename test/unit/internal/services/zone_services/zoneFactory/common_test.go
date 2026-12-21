package zoneFactory_test

import (
	"github.com/Tariomka/hommoe_custom_templates/internal/models"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services/zone_service_interfaces"
)

func newZoneFactory() zone_service_interfaces.IZoneFactory {
	return zone_services.NewZoneFactory(zone_services.NewCastleFactory(), zone_services.NewRoadFactory())
}

func newUnitTuning() models.GenerationTuning {
	return models.GenerationTuning{
		ContentScale:                   1,
		ResourceDensityMultiplier:      1,
		StructureDensityMultiplier:     1,
		NeutralStackStrengthMultiplier: 1,
		BorderGuardStrengthMultiplier:  1,
	}
}
