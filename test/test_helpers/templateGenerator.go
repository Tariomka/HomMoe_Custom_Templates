package test_helpers

import (
	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/connection_editor"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/template_generator"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/template_generator/generation_tuning"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/template_generator/providers"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/template_generator/providers/topology/base"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services"
)

// NewTemplateGenerator builds the generator with the same collaborators
// internal/composition wires for production.
func NewTemplateGenerator(configuration *config.GeneratorConfig) template_generator.ITemplateGenerator {
	castleFactory := zone_services.NewCastleFactory()
	roadFactory := zone_services.NewRoadFactory()
	roadPolicy := zone_services.NewRoadPolicyService(roadFactory)
	zoneFactory := zone_services.NewZoneFactory(castleFactory, roadFactory)
	zoneClassifier := zone_services.NewZoneTierService()
	zoneEditor := connection_editor.NewZoneEditorService(castleFactory, roadPolicy, zoneFactory, zoneClassifier)
	zoneLabelProvider := zone_services.NewZoneLabelProvider()
	connectionService := base.NewTopologyConnectionService(zoneLabelProvider)

	return template_generator.NewTemplateGenerator(
		configuration,
		zoneLabelProvider,
		roadPolicy,
		generation_tuning.NewGenerationTuningFactory(),
		providers.NewContentLimitProvider(),
		providers.NewMandatoryContentProvider(zoneClassifier, zoneEditor),
		providers.NewGameRulesProvider(),
		providers.NewGladiatorArenaProvider(zoneClassifier),
		providers.NewTopologyProvider(
			NewTopologyServiceLookup(zoneFactory, roadFactory, zoneLabelProvider, connectionService)),
		providers.NewZoneLayoutProvider())
}
