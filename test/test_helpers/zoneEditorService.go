package test_helpers

import (
	"github.com/Tariomka/hommoe_custom_templates/internal/services/connection_editor"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/connection_editor/connection_editor_interfaces"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services"
)

// NewZoneEditorService builds a ZoneEditorService with the same collaborators the
// composition root wires, for tests that need a working editor rather than a mock.
func NewZoneEditorService() connection_editor_interfaces.IZoneEditorService {
	castleFactory := zone_services.NewCastleFactory()
	roadFactory := zone_services.NewRoadFactory()

	return connection_editor.NewZoneEditorService(
		castleFactory,
		zone_services.NewRoadPolicyService(roadFactory),
		zone_services.NewZoneFactory(castleFactory, roadFactory),
		zone_services.NewZoneTierService(),
	)
}
