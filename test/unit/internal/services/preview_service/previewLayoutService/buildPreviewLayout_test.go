package previewLayoutService_test

import (
	"math"
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/preview"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/preview_service"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const layoutSide = 700.0

func TestWhenTemplateIsNil_ReturnsEmptyLayout(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	expected := preview.Layout{Positions: map[string]data.Vec2[float64]{}}

	// Act
	actual := service.BuildPreviewLayout(nil, config.TopologyRandom, layoutSide)

	// Assert
	assert.Equal(t, expected, actual)
}

func TestWhenTemplateHasNoVariants_ReturnsEmptyLayout(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	expected := preview.Layout{Positions: map[string]data.Vec2[float64]{}}

	// Act
	actual := service.BuildPreviewLayout(&template_model.Template{}, config.TopologyRandom, layoutSide)

	// Assert
	assert.Equal(t, expected, actual)
}

func TestWhenVariantHasNoZones_ReturnsEmptyLayout(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	expected := preview.Layout{Positions: map[string]data.Vec2[float64]{}}

	// Act
	actual := service.BuildPreviewLayout(templateWith(nil, nil), config.TopologyRandom, layoutSide)

	// Assert
	assert.Equal(t, expected, actual)
}

func TestWhenZonesWithoutPositionsAreLaidOut_EveryZoneStaysInsideTheCanvas(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		namedZone("Spawn-A"), namedZone("Spawn-B"),
		namedZone("Neutral-C"), namedZone("Neutral-D"),
	}
	connections := []template_model.Connection{
		directConnection("Spawn-A", "Neutral-C"),
		directConnection("Neutral-C", "Spawn-B"),
		directConnection("Spawn-B", "Neutral-D"),
		directConnection("Neutral-D", "Spawn-A"),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, layoutSide)

	// Assert
	require.Len(t, layout.Positions, len(zones))
	for zoneName, zonePosition := range layout.Positions {
		assert.True(t,
			zonePosition.X >= 0 && zonePosition.X <= layoutSide &&
				zonePosition.Y >= 0 && zonePosition.Y <= layoutSide,
			"zone %s at %v escapes the canvas", zoneName, zonePosition)
	}
}

func TestWhenAllZonesHaveManualPositions_PlacesThemVerbatim(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		manualZone("Spawn-A", 0.25, 0.5),
		manualZone("Neutral-B", 0.75, 0.5),
	}
	expected := map[string]data.Vec2[float64]{
		"Spawn-A":   data.NewVec2(175.0, 350.0),
		"Neutral-B": data.NewVec2(525.0, 350.0),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyRandom, layoutSide)

	// Assert
	assert.Equal(t, expected, layout.Positions)
}

func TestWhenTwoZonesAreLessThanAPixelApart_TheirCentresDiffer(t *testing.T) {
	t.Parallel()
	// Arrange - the two manual positions are 0.3px apart on the canvas, which
	// the old integer layout collapsed onto the same pixel.
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		manualZone("Spawn-A", 0.5, 0.5),
		manualZone("Neutral-B", 0.5+0.3/layoutSide, 0.5),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyRandom, layoutSide)

	// Assert
	assert.NotEqual(t, layout.Positions["Spawn-A"], layout.Positions["Neutral-B"])
}

func TestWhenFixedGeometryTopologyIsLaidOut_PreservesRelativeGeometry(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.1, 0.5),
		positionedZone("Neutral-B", 0.5, 0.5),
		positionedZone("Spawn-C", 0.9, 0.5),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologySquare, layoutSide)

	// Assert - the middle zone must stay the exact midpoint of the outer two.
	require.Len(t, layout.Positions, len(zones))
	left := layout.Positions["Spawn-A"]
	middle := layout.Positions["Neutral-B"]
	right := layout.Positions["Spawn-C"]
	assert.Equal(t, left.Add(right).MultiplyScalar(0.5), middle)
}

func TestWhenGeometricHubTopologyIsLaidOut_FigureKeepsExtraBorderClearance(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.1, 0.5),
		positionedZone("Neutral-B", 0.5, 0.5),
		positionedZone("Spawn-C", 0.9, 0.5),
	}

	// Act
	hubLayout := service.BuildPreviewLayout(
		templateWith(zones, nil), config.TopologyGeometricHub, layoutSide)
	squareLayout := service.BuildPreviewLayout(
		templateWith(zones, nil), config.TopologySquare, layoutSide)

	// Assert - the same figure must span less width under Geometric Hub than
	// under the other fixed-geometry topologies (extra edge inset applied).
	hubWidth := hubLayout.Positions["Spawn-C"].X - hubLayout.Positions["Spawn-A"].X
	squareWidth := squareLayout.Positions["Spawn-C"].X - squareLayout.Positions["Spawn-A"].X
	assert.Less(t, hubWidth, squareWidth)
}

func TestWhenGeometricHubHasSixPlayers_FigureSitsCloserToBorder(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	crowdedZones := []template_model.Zone{
		positionedZone("Spawn-A", 0.1, 0.5),
		positionedZone("Spawn-B", 0.3, 0.2),
		positionedZone("Spawn-C", 0.5, 0.8),
		positionedZone("Spawn-D", 0.7, 0.2),
		positionedZone("Spawn-E", 0.9, 0.5),
		positionedZone("Spawn-F", 0.5, 0.5),
	}
	sparseZones := []template_model.Zone{
		positionedZone("Spawn-A", 0.1, 0.5),
		positionedZone("Neutral-B", 0.3, 0.2),
		positionedZone("Neutral-C", 0.5, 0.8),
		positionedZone("Neutral-D", 0.7, 0.2),
		positionedZone("Spawn-E", 0.9, 0.5),
		positionedZone("Neutral-F", 0.5, 0.5),
	}

	// Act
	crowdedLayout := service.BuildPreviewLayout(
		templateWith(crowdedZones, nil), config.TopologyGeometricHub, layoutSide)
	sparseLayout := service.BuildPreviewLayout(
		templateWith(sparseZones, nil), config.TopologyGeometricHub, layoutSide)

	// Assert - six or more players shrink the edge inset, letting the same
	// figure scale further toward the border (players further from the hub).
	crowdedWidth := crowdedLayout.Positions["Spawn-E"].X - crowdedLayout.Positions["Spawn-A"].X
	sparseWidth := sparseLayout.Positions["Spawn-E"].X - sparseLayout.Positions["Spawn-A"].X
	assert.Greater(t, crowdedWidth, sparseWidth)
}

func TestWhenZoneNameStartsWithSpawn_MarksZoneAsPlayer(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Neutral-B")}
	connections := []template_model.Connection{directConnection("Spawn-A", "Neutral-B")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, layoutSide)

	// Assert
	playerFlags := map[string]bool{}
	for _, zone := range layout.Zones {
		playerFlags[zone.Name] = zone.Type == preview.ZoneTypePlayer
	}
	assert.Equal(t, map[string]bool{"Spawn-A": true, "Neutral-B": false}, playerFlags)
}

func TestWhenZoneIsNamedHub_MarksZoneAsHub(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Hub")}
	connections := []template_model.Connection{directConnection("Spawn-A", "Hub")}

	// Act
	layout := service.BuildPreviewLayout(
		templateWith(zones, connections), config.TopologyRandom, layoutSide)

	// Assert
	hubFlags := map[string]bool{}
	for _, zone := range layout.Zones {
		hubFlags[zone.Name] = zone.Type == preview.ZoneTypeHub
	}
	assert.Equal(t, map[string]bool{"Spawn-A": false, "Hub": true}, hubFlags)
}

func TestWhenSpawnMainObjectNamesPlayer_ParsesOwnerNumber(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zone := namedZone("Spawn-A")
	zone.MainObjects = []template_model.MainObject{{Type: "Spawn", Spawn: "Player3"}}
	zones := []template_model.Zone{zone, namedZone("Neutral-B")}
	connections := []template_model.Connection{directConnection("Spawn-A", "Neutral-B")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, layoutSide)

	// Assert
	owners := map[string]int{}
	for _, previewZone := range layout.Zones {
		owners[previewZone.Name] = previewZone.Owner
	}
	assert.Equal(t, 3, owners["Spawn-A"])
}

func TestWhenZoneHasCityMainObjects_CountsCastles(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zone := namedZone("Neutral-B")
	zone.MainObjects = []template_model.MainObject{{Type: "City"}, {Type: "City"}}
	zones := []template_model.Zone{namedZone("Spawn-A"), zone}
	connections := []template_model.Connection{directConnection("Spawn-A", "Neutral-B")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, layoutSide)

	// Assert
	castles := map[string]int{}
	for _, previewZone := range layout.Zones {
		castles[previewZone.Name] = previewZone.Castles
	}
	assert.Equal(t, 2, castles["Neutral-B"])
}

func TestWhenConnectionTypeIsPortal_MarksPreviewConnectionAsPortal(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Neutral-B")}
	connections := []template_model.Connection{
		{From: "Spawn-A", To: "Neutral-B", ConnectionType: "Portal"},
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, layoutSide)

	// Assert
	require.Len(t, layout.Connections, 1)
	assert.True(t, layout.Connections[0].IsPortal())
}

// The projected road state is read from the declared type and road flag alone,
// which is what the canvases colour their edges by.
func TestWhenAConnectionIsFlaggedRoadless_TheProjectedEdgeCarriesNoRoad(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())

	// Act
	layout := service.BuildPreviewLayout(
		roadTemplate("Direct", new(false)), config.TopologyRandom, layoutSide)

	// Assert
	require.Len(t, layout.Connections, 1)
	assert.False(t, layout.Connections[0].HasRoad)
}

func TestWhenAConnectionIsFlaggedRoaded_TheProjectedEdgeCarriesARoad(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())

	// Act
	layout := service.BuildPreviewLayout(
		roadTemplate("Direct", new(true)), config.TopologyRandom, layoutSide)

	// Assert
	require.Len(t, layout.Connections, 1)
	assert.True(t, layout.Connections[0].HasRoad)
}

func TestWhenADirectConnectionCarriesNoRoadFlag_TheProjectedEdgeCarriesNoRoad(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())

	// Act
	layout := service.BuildPreviewLayout(roadTemplate("Direct", nil), config.TopologyRandom, layoutSide)

	// Assert
	require.Len(t, layout.Connections, 1)
	assert.False(t, layout.Connections[0].HasRoad)
}

func TestWhenAPortalCarriesNoRoadFlag_TheProjectedEdgeCarriesARoad(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())

	// Act
	layout := service.BuildPreviewLayout(roadTemplate("Portal", nil), config.TopologyRandom, layoutSide)

	// Assert
	require.Len(t, layout.Connections, 1)
	assert.True(t, layout.Connections[0].HasRoad)
}

func TestWhenAPortalIsFlaggedRoadless_TheProjectedEdgeIsARoadlessPortal(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())

	// Act
	layout := service.BuildPreviewLayout(
		roadTemplate("Portal", new(false)), config.TopologyRandom, layoutSide)

	// Assert
	require.Len(t, layout.Connections, 1)
	assert.Equal(t,
		[]bool{false, true},
		[]bool{layout.Connections[0].HasRoad, layout.Connections[0].ExplicitPortal})
}

// Both the road and the shape classifiers ignore case, so a lower-cased portal
// is a roaded portal drawn with the portal shape.
func TestWhenAPortalTypeIsLowerCased_TheProjectedEdgeIsAPortalShapedExplicitPortal(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())

	// Act
	layout := service.BuildPreviewLayout(roadTemplate("portal", nil), config.TopologyRandom, layoutSide)

	// Assert
	require.Len(t, layout.Connections, 1)
	assert.Equal(t,
		[]bool{true, true},
		[]bool{layout.Connections[0].ExplicitPortal, layout.Connections[0].IsPortal()})
}

// Portal placement rules make a connection portal-shaped without making it an
// explicit portal, so its missing road flag still means roadless.
func TestWhenADirectConnectionCarriesPortalRules_TheProjectedEdgeIsRoadlessAndNotAPortal(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	template := roadTemplate("Direct", nil)
	template.Variants[0].Connections[0].PortalPlacementRulesFrom =
		[]template_model.PlacementRule{{Type: "MainObject"}}

	// Act
	layout := service.BuildPreviewLayout(template, config.TopologyRandom, layoutSide)

	// Assert
	require.Len(t, layout.Connections, 1)
	assert.Equal(t,
		[]bool{false, false, true},
		[]bool{
			layout.Connections[0].HasRoad,
			layout.Connections[0].ExplicitPortal,
			layout.Connections[0].IsPortal(),
		})
}

func TestWhenZoneHasGladiatorArenaMainObject_MarksZoneAsArena(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zone := namedZone("Neutral-B")
	zone.MainObjects = []template_model.MainObject{{Type: "GladiatorArena"}}
	zones := []template_model.Zone{namedZone("Spawn-A"), zone}
	connections := []template_model.Connection{directConnection("Spawn-A", "Neutral-B")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, layoutSide)

	// Assert
	arenaFlags := map[string]bool{}
	for _, previewZone := range layout.Zones {
		arenaFlags[previewZone.Name] = previewZone.HasArena()
	}
	assert.Equal(t, map[string]bool{"Spawn-A": false, "Neutral-B": true}, arenaFlags)
}

func TestWhenConnectionTypeIsGladiatorArena_MarksPreviewConnectionAsArena(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Neutral-B")}
	connections := []template_model.Connection{
		{From: "Spawn-A", To: "Neutral-B", ConnectionType: "GladiatorArena"},
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, layoutSide)

	// Assert
	require.Len(t, layout.Connections, 1)
	assert.True(t, layout.Connections[0].IsGladiatorArena())
}

func TestWhenConnectionTypeIsProximity_MarksPreviewConnectionAsProximity(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Neutral-B")}
	connections := []template_model.Connection{
		{From: "Spawn-A", To: "Neutral-B", ConnectionType: "Proximity"},
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, layoutSide)

	// Assert
	require.Len(t, layout.Connections, 1)
	assert.Equal(t, preview.ConnectionTypeProximity, layout.Connections[0].Type)
}

func TestWhenConnectionEndpointHasNoPosition_SkipsThatConnection(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Neutral-B")}
	connections := []template_model.Connection{
		directConnection("Spawn-A", "Neutral-B"),
		directConnection("Spawn-A", "Ghost-Zone"),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, layoutSide)

	// Assert
	assert.Len(t, layout.Connections, 1)
}

func TestWhenTwoConnectionsShareTheSameZonePair_FansOutTheirControlPoints(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Neutral-B")}
	connections := []template_model.Connection{
		directConnection("Spawn-A", "Neutral-B"),
		directConnection("Spawn-A", "Neutral-B"),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, layoutSide)

	// Assert
	require.Len(t, layout.Connections, 2)
	assert.NotEqual(t, layout.Connections[0].Ctrl, layout.Connections[1].Ctrl)
}

func TestWhenZeroAngleZoneIsSet_RotatesTheRingToStartAtThatZone(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		namedZone("Spawn-A"), namedZone("Neutral-B"),
		namedZone("Spawn-C"), namedZone("Neutral-D"),
	}
	connections := []template_model.Connection{
		directConnection("Spawn-A", "Neutral-B"),
		directConnection("Neutral-B", "Spawn-C"),
		directConnection("Spawn-C", "Neutral-D"),
		directConnection("Neutral-D", "Spawn-A"),
	}
	defaultLayout := service.BuildPreviewLayout(
		templateWith(zones, connections), config.TopologyRandom, layoutSide)
	pivotedTemplate := templateWith(zones, connections)
	pivotedTemplate.Variants[0].Orientation = template_model.Orientation{ZeroAngleZone: "Spawn-C"}

	// Act
	pivotedLayout := service.BuildPreviewLayout(pivotedTemplate, config.TopologyRandom, layoutSide)

	// Assert - Spawn-C takes the ring slot Spawn-A had without the pivot.
	assert.Equal(t, defaultLayout.Positions["Spawn-A"], pivotedLayout.Positions["Spawn-C"])
}

// ── ring / default dispatch ──────────────────────────────────────────

func TestWhenZonesLackPositions_PositionsEveryZone(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Spawn-B"), namedZone("Neutral-C")}
	connections := []template_model.Connection{
		directConnection("Spawn-A", "Spawn-B"),
		directConnection("Spawn-B", "Neutral-C"),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	assert.Len(t, layout.Positions, 3)
}

func TestWhenTopologyIsUnknown_UsesTheRandomLayout(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Neutral-B"), namedZone("Neutral-C")}
	connections := []template_model.Connection{
		directConnection("Spawn-A", "Neutral-B"),
		directConnection("Neutral-B", "Neutral-C"),
	}
	template := templateWith(zones, connections)
	expected := service.BuildPreviewLayout(template, config.TopologyRandom, layoutSide)

	// Act
	actual := service.BuildPreviewLayout(template, config.MapTopology("Unknown"), layoutSide)

	// Assert
	assert.Equal(t, expected.Positions, actual.Positions)
}

func TestWhenZonesLackPositions_ComputesPositiveZoneRadius(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Spawn-B"), namedZone("Neutral-C")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyRandom, 600)

	// Assert
	assert.Positive(t, layout.ZoneRadius)
}

func TestWhenOnlyOneZoneExists_CentersItOnCanvas(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyRandom, 600)

	// Assert
	assert.Equal(t, data.NewVec2(300.0, 300.0), layout.Positions["Spawn-A"])
}

func TestWhenZoneIsNamedHub_PlacesItAtCanvasCenter(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Hub"), namedZone("Spawn-A"), namedZone("Spawn-B")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyRandom, 600)

	// Assert
	assert.Equal(t, data.NewVec2(300.0, 300.0), layout.Positions["Hub"])
}

// ── implicit hub rejection ───────────────────────────────────────────

func TestWhenNeutralTouchesEverySpawn_DoesNotCenterIt(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		namedZone("Spawn-A"), namedZone("Spawn-B"), namedZone("Spawn-C"), namedZone("Neutral-H"),
	}
	connections := []template_model.Connection{
		directConnection("Neutral-H", "Spawn-A"),
		directConnection("Neutral-H", "Spawn-B"),
		directConnection("Neutral-H", "Spawn-C"),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	assert.NotEqual(t, data.NewVec2(300.0, 300.0), layout.Positions["Neutral-H"])
}

func TestWhenNeutralTouchesEverySpawn_DoesNotFlagItAsHub(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		namedZone("Spawn-A"), namedZone("Spawn-B"), namedZone("Spawn-C"), namedZone("Neutral-H"),
	}
	connections := []template_model.Connection{
		directConnection("Neutral-H", "Spawn-A"),
		directConnection("Neutral-H", "Spawn-B"),
		directConnection("Neutral-H", "Spawn-C"),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	flaggedHubs := []string{}
	for _, previewZone := range layout.Zones {
		if previewZone.Type == preview.ZoneTypeHub {
			flaggedHubs = append(flaggedHubs, previewZone.Name)
		}
	}
	assert.Empty(t, flaggedHubs)
}

func TestWhenNeutralOnlyConnectsTwoSpawns_FlagsNoHub(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Spawn-B"), namedZone("Neutral-H")}
	connections := []template_model.Connection{
		directConnection("Neutral-H", "Spawn-A"),
		directConnection("Neutral-H", "Spawn-B"),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	flaggedHubs := []string{}
	for _, previewZone := range layout.Zones {
		if previewZone.Type == preview.ZoneTypeHub {
			flaggedHubs = append(flaggedHubs, previewZone.Name)
		}
	}
	assert.Empty(t, flaggedHubs)
}

func TestWhenZoneIsExplicitlyNamedHub_FlagsOnlyThatZoneAsHub(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Hub"), namedZone("Spawn-A"), namedZone("Spawn-B")}
	connections := []template_model.Connection{
		directConnection("Hub", "Spawn-A"),
		directConnection("Hub", "Spawn-B"),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	flaggedHubs := []string{}
	for _, previewZone := range layout.Zones {
		if previewZone.Type == preview.ZoneTypeHub {
			flaggedHubs = append(flaggedHubs, previewZone.Name)
		}
	}
	assert.Equal(t, []string{"Hub"}, flaggedHubs)
}

func TestWhenTwoHubZonesExist_PositionsEveryZone(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		namedZone("Hub-A"), namedZone("Hub-B"), namedZone("Spawn-A"), namedZone("Spawn-B"),
	}
	connections := []template_model.Connection{
		directConnection("Hub-A", "Spawn-A"),
		directConnection("Hub-B", "Spawn-B"),
		directConnection("Hub-A", "Hub-B"),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	assert.Len(t, layout.Positions, 4)
}

// ── scatter (Random) dispatch ────────────────────────────────────────

func TestWhenRandomTopologyZonesHavePositions_PositionsEveryZone(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.2, 0.2),
		positionedZone("Spawn-B", 0.8, 0.8),
		positionedZone("Neutral-C", 0.5, 0.5),
	}
	connections := []template_model.Connection{
		directConnection("Spawn-A", "Neutral-C"),
		directConnection("Neutral-C", "Spawn-B"),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	assert.Len(t, layout.Positions, 3)
}

func TestWhenRandomTopologyHasNoConnections_PositionsEveryZone(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.1, 0.1),
		positionedZone("Spawn-B", 0.9, 0.9),
		positionedZone("Neutral-C", 0.5, 0.5),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyRandom, 600)

	// Assert
	assert.Len(t, layout.Positions, 3)
}

func TestWhenRandomTopologyZonesLackPositions_FallsBackToRingLayout(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Spawn-B"), namedZone("Neutral-C")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyRandom, 600)

	// Assert
	assert.Len(t, layout.Positions, 3)
}

// ── circles ring dispatch ────────────────────────────────────────────

func TestWhenCirclesZonesSpanMultipleRings_PositionsEveryZone(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		ringedZone("Spawn-A", 0, 0.1, 0.1),
		ringedZone("Spawn-B", 0, 0.9, 0.1),
		ringedZone("Neutral-C", 1, 0.5, 0.5),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyCircles, 600)

	// Assert
	assert.Len(t, layout.Positions, 3)
}

func TestWhenCirclesZonesShareOneRing_PositionsEveryZone(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		ringedZone("Spawn-A", 0, 0.2, 0.2),
		ringedZone("Spawn-B", 0, 0.8, 0.8),
		ringedZone("Spawn-C", 0, 0.5, 0.5),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyCircles, 600)

	// Assert
	assert.Len(t, layout.Positions, 3)
}

func TestWhenCirclesTopologyHasOneZone_CentersItOnCanvas(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{ringedZone("Spawn-A", 0, 0.5, 0.5)}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyCircles, 600)

	// Assert
	assert.Equal(t, data.NewVec2(300.0, 300.0), layout.Positions["Spawn-A"])
}

// ── connection rendering ─────────────────────────────────────────────

func TestWhenDirectConnectionExists_CollectsIt(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Spawn-B")}
	connections := []template_model.Connection{directConnection("Spawn-A", "Spawn-B")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	assert.Len(t, layout.Connections, 1)
}

func TestWhenDirectConnectionExists_DoesNotFlagItAsPortal(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Spawn-B")}
	connections := []template_model.Connection{directConnection("Spawn-A", "Spawn-B")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	require.Len(t, layout.Connections, 1)
	assert.False(t, layout.Connections[0].IsPortal())
}

func TestWhenPortalConnectionExists_FlagsExactlyOnePortal(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Spawn-B"), namedZone("Neutral-C")}
	connections := []template_model.Connection{
		directConnection("Spawn-A", "Neutral-C"),
		directConnection("Neutral-C", "Spawn-B"),
		{From: "Spawn-A", To: "Spawn-B", ConnectionType: "Portal"},
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	portalCount := 0
	for _, previewConnection := range layout.Connections {
		if previewConnection.IsPortal() {
			portalCount++
		}
	}
	assert.Equal(t, 1, portalCount)
}

func TestWhenConnectionReferencesUnknownZone_SkipsIt(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Spawn-B")}
	connections := []template_model.Connection{directConnection("Spawn-A", "Missing-X")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	assert.Empty(t, layout.Connections)
}

func TestWhenConnectionSourceIsUnknownZone_SkipsIt(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Spawn-B")}
	connections := []template_model.Connection{directConnection("Missing-X", "Spawn-B")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	assert.Empty(t, layout.Connections)
}

// ── two-cluster (tournament) templates ───────────────────────────────

func TestWhenTemplateHasTwoClusters_PositionsEveryZone(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		namedZone("Spawn-A"), namedZone("Neutral-X"),
		namedZone("Spawn-B"), namedZone("Neutral-Y"),
	}
	connections := []template_model.Connection{
		directConnection("Spawn-A", "Neutral-X"),
		directConnection("Spawn-B", "Neutral-Y"),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	assert.Len(t, layout.Positions, 4)
}

// ── zone classification side-effects ─────────────────────────────────

func TestWhenZoneHasSpawnMainObject_ClassifiesItAsOwnedPlayerZone(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		{Name: "Spawn-A", MainObjects: []template_model.MainObject{{Type: "Spawn", Spawn: "Player1"}}},
	}
	expected := preview.Zone{
		Name:    "Spawn-A",
		Label:   "A",
		Center:  data.NewVec2(300.0, 300.0),
		Type:    preview.ZoneTypePlayer,
		Quality: neutral_zone.QualityUnknown,
		Castles: 1,
		Owner:   1,
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyRandom, 600)

	// Assert
	require.Len(t, layout.Zones, 1)
	assert.Equal(t, expected, layout.Zones[0])
}

func TestWhenZoneHasTwoCityMainObjects_CountsTwoCastles(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		{Name: "Neutral-Z", MainObjects: []template_model.MainObject{{Type: "City"}, {Type: "City"}}},
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyRandom, 600)

	// Assert
	require.Len(t, layout.Zones, 1)
	assert.Equal(t, 2, layout.Zones[0].Castles)
}

func TestWhenZoneCarriesARecordedTier_ColoursItWithThatTierInsteadOfInferring(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zone := lowTierZone("Neutral-Z")
	zone.Quality = new(neutral_zone.QualityHigh)

	// Act
	layout := service.BuildPreviewLayout(templateWith([]template_model.Zone{zone}, nil), config.TopologyRandom, 600)

	// Assert
	require.Len(t, layout.Zones, 1)
	assert.Equal(t, neutral_zone.QualityHigh, layout.Zones[0].Quality)
}

func TestWhenZoneCarriesNoRecordedTier_ColoursItWithTheInferredTier(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zone := lowTierZone("Neutral-Z")

	// Act
	layout := service.BuildPreviewLayout(templateWith([]template_model.Zone{zone}, nil), config.TopologyRandom, 600)

	// Assert
	require.Len(t, layout.Zones, 1)
	assert.Equal(t, neutral_zone.QualityLow, layout.Zones[0].Quality)
}

// ── parallel connection fanning ──────────────────────────────────────

func TestWhenOnlyOneEdgeConnectsAPair_KeepsControlPointOnMidpoint(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.2, 0.5),
		positionedZone("Spawn-B", 0.8, 0.5),
	}
	connections := []template_model.Connection{directConnection("Spawn-A", "Spawn-B")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	require.Len(t, layout.Connections, 1)
	edge := layout.Connections[0]
	midX := float64(edge.Start.X+edge.End.X) / 2.0
	midY := float64(edge.Start.Y+edge.End.Y) / 2.0
	distanceFromMidpoint := math.Hypot(float64(edge.Ctrl.X)-midX, float64(edge.Ctrl.Y)-midY)
	assert.LessOrEqual(t, distanceFromMidpoint, 1.5)
}

func TestWhenParallelEdgesConnectSamePair_GivesThemDistinctControlPoints(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.2, 0.5),
		positionedZone("Spawn-B", 0.8, 0.5),
	}
	connections := []template_model.Connection{
		directConnection("Spawn-A", "Spawn-B"),
		directConnection("Spawn-A", "Spawn-B"),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	require.Len(t, layout.Connections, 2)
	assert.NotEqual(t, layout.Connections[0].Ctrl, layout.Connections[1].Ctrl)
}

func TestWhenParallelEdgesConnectSamePair_BulgesThemSymmetricallyAboutMidpoint(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.2, 0.5),
		positionedZone("Spawn-B", 0.8, 0.5),
	}
	connections := []template_model.Connection{
		directConnection("Spawn-A", "Spawn-B"),
		directConnection("Spawn-A", "Spawn-B"),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	require.Len(t, layout.Connections, 2)
	first, second := layout.Connections[0], layout.Connections[1]
	midX := float64(first.Start.X+first.End.X) / 2.0
	midY := float64(first.Start.Y+first.End.Y) / 2.0
	averageX := float64(first.Ctrl.X+second.Ctrl.X) / 2.0
	averageY := float64(first.Ctrl.Y+second.Ctrl.Y) / 2.0
	averageDistanceFromMidpoint := math.Hypot(averageX-midX, averageY-midY)
	assert.LessOrEqual(t, averageDistanceFromMidpoint, 1.5)
}

// ── fixed-geometry (Square/Geometric/Cross/Fractal) dispatch ─────────

func TestWhenFixedGeometryTopologyHasOneZone_CentersItOnCanvas(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{positionedZone("Spawn-A", 0.3, 0.7)}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologySquare, 600)

	// Assert
	assert.Equal(t, data.NewVec2(300.0, 300.0), layout.Positions["Spawn-A"])
}

func TestWhenFixedGeometryZonesShareOnePosition_PositionsBothAtSamePoint(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.5, 0.5),
		positionedZone("Spawn-B", 0.5, 0.5),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologySquare, 600)

	// Assert
	assert.Equal(t, layout.Positions["Spawn-A"], layout.Positions["Spawn-B"])
}

func TestWhenFixedGeometryZonesLackPositions_FallsBackToRingLayout(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Spawn-B"), namedZone("Neutral-C")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologySquare, 600)

	// Assert
	assert.Len(t, layout.Positions, 3)
}

// ── circles ring edge cases ──────────────────────────────────────────

func TestWhenCirclesZoneLacksRingStamp_StillPositionsEveryZone(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	missingRingZone := positionedZone("Neutral-C", 0.5, 0.5)
	zones := []template_model.Zone{
		ringedZone("Spawn-A", 0, 0.1, 0.1),
		ringedZone("Spawn-B", 0, 0.9, 0.1),
		missingRingZone,
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyCircles, 600)

	// Assert
	assert.Len(t, layout.Positions, 3)
}

func TestWhenCirclesOuterRingHasSingleZone_PositionsEveryZone(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		ringedZone("Neutral-C", 1, 0.4, 0.4),
		ringedZone("Neutral-D", 1, 0.6, 0.4),
		ringedZone("Neutral-E", 1, 0.5, 0.6),
		ringedZone("Spawn-A", 0, 0.5, 0.9),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyCircles, 600)

	// Assert
	assert.Len(t, layout.Positions, 4)
}

func TestWhenCirclesOuterRingIsOvercrowded_ShrinksZoneRadiusBelowMaximum(t *testing.T) {
	t.Parallel()
	// Arrange - 23 zones on one ring force the ring circumference past the
	// draw radius at the maximum zone size, so the binary search must shrink.
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{ringedZone("Neutral-Center", 1, 0.5, 0.5)}
	for index := range 23 {
		angle := 2.0 * math.Pi * float64(index) / 23.0
		zones = append(zones, ringedZone(
			"Neutral-"+string(rune('A'+index)), 0,
			0.5+0.4*math.Cos(angle), 0.5+0.4*math.Sin(angle)))
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyCircles, 600)

	// Assert
	assert.Less(t, layout.ZoneRadius, 33.0)
}

// ── scatter edge cases ───────────────────────────────────────────────

func TestWhenRandomTopologyHasOneZone_CentersItOnCanvas(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{positionedZone("Spawn-A", 0.2, 0.8)}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyRandom, 600)

	// Assert
	assert.Equal(t, data.NewVec2(300.0, 300.0), layout.Positions["Spawn-A"])
}

func TestWhenConnectedScatterZonesShareOnePosition_PositionsBothZones(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.5, 0.5),
		positionedZone("Spawn-B", 0.5, 0.5),
	}
	connections := []template_model.Connection{directConnection("Spawn-A", "Spawn-B")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	assert.Len(t, layout.Positions, 2)
}

func TestWhenUnconnectedZoneLiesFarFromTightPair_KeepsEveryZoneInsideCanvas(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.0, 0.0),
		positionedZone("Spawn-B", 0.001, 0.0),
		positionedZone("Neutral-C", 1.0, 1.0),
	}
	connections := []template_model.Connection{directConnection("Spawn-A", "Spawn-B")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	outOfBounds := []string{}
	for name, point := range layout.Positions {
		if point.X < 0 || point.Y < 0 || point.X > 600 || point.Y > 600 {
			outOfBounds = append(outOfBounds, name)
		}
	}
	assert.Empty(t, outOfBounds)
}

func TestWhenThirdZoneLiesOnConnectionLine_NudgesItOffTheLine(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.1, 0.5),
		positionedZone("Spawn-B", 0.9, 0.5),
		positionedZone("Neutral-C", 0.5, 0.5),
	}
	connections := []template_model.Connection{directConnection("Spawn-A", "Spawn-B")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	assert.NotEqual(t, layout.Positions["Spawn-A"].Y, layout.Positions["Neutral-C"].Y)
}

// ── scatter adjacency filtering ──────────────────────────────────────

func TestWhenScatterConnectionIsPortal_IgnoresItForAdjacency(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.2, 0.2),
		positionedZone("Spawn-B", 0.8, 0.8),
		positionedZone("Neutral-C", 0.5, 0.5),
	}
	portalOnly := []template_model.Connection{{From: "Spawn-A", To: "Spawn-B", ConnectionType: "Portal"}}
	unconnectedLayout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyRandom, 600)

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, portalOnly), config.TopologyRandom, 600)

	// Assert
	assert.Equal(t, unconnectedLayout.Positions, layout.Positions)
}

func TestWhenScatterConnectionReferencesUnknownZone_IgnoresItForAdjacency(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.2, 0.2),
		positionedZone("Spawn-B", 0.8, 0.8),
	}
	danglingOnly := []template_model.Connection{directConnection("Spawn-A", "Missing-X")}
	unconnectedLayout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyRandom, 600)

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, danglingOnly), config.TopologyRandom, 600)

	// Assert
	assert.Equal(t, unconnectedLayout.Positions, layout.Positions)
}

func TestWhenScatterConnectionIsSelfLoop_IgnoresItForAdjacency(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.2, 0.2),
		positionedZone("Spawn-B", 0.8, 0.8),
	}
	selfLoopOnly := []template_model.Connection{directConnection("Spawn-A", "Spawn-A")}
	unconnectedLayout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyRandom, 600)

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, selfLoopOnly), config.TopologyRandom, 600)

	// Assert
	assert.Equal(t, unconnectedLayout.Positions, layout.Positions)
}

// ── manual-position dispatch ─────────────────────────────────────────

func TestWhenAllZonesHaveManualPositions_PlacesThemAtScaledCoordinates(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		manualZone("Spawn-A", 0.25, 0.5),
		manualZone("Spawn-B", 0.75, 0.5),
		manualZone("Spawn-C", 0.5, 0.25),
	}
	expected := map[string]data.Vec2[float64]{
		"Spawn-A": data.NewVec2(150.0, 300.0),
		"Spawn-B": data.NewVec2(450.0, 300.0),
		"Spawn-C": data.NewVec2(300.0, 150.0),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyRandom, 600)

	// Assert
	assert.Equal(t, expected, layout.Positions)
}

func TestWhenManualZonesCoincide_KeepsControlPointOnSharedPoint(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		manualZone("Spawn-A", 0.5, 0.5),
		manualZone("Spawn-B", 0.5, 0.5),
	}
	connections := []template_model.Connection{directConnection("Spawn-A", "Spawn-B")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	require.Len(t, layout.Connections, 1)
	assert.Equal(t, layout.Connections[0].Start, layout.Connections[0].Ctrl)
}

func TestWhenAZoneSitsNearAConnectionsChord_TheEdgeBendsAboveIt(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	connections := []template_model.Connection{directConnection("Spawn-A", "Spawn-B")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(obstructedManualZones(), connections), config.TopologyRandom, 600)

	// Assert
	require.Len(t, layout.Connections, 1)
	assert.Less(t, layout.Connections[0].Ctrl.Y, 300.0)
}

func TestWhenConnectionsAreLaidOut_TheEdgesFollowTheSharedCurveLayout(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	connections := []template_model.Connection{
		directConnection("Spawn-A", "Spawn-B"),
		directConnection("Spawn-B", "Spawn-A"),
		directConnection("Spawn-A", "Neutral-C"),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(obstructedManualZones(), connections), config.TopologyRandom, 600)

	// Assert
	expected := make([]data.Vec2[float64], 0, len(connections))
	for _, curve := range (preview.ConnectionCurveLayout{
		Positions:  layout.Positions,
		ZoneRadius: layout.ZoneRadius,
	}).Build(connections) {
		expected = append(expected, curve.Control)
	}
	actual := make([]data.Vec2[float64], 0, len(layout.Connections))
	for _, connection := range layout.Connections {
		actual = append(actual, connection.Ctrl)
	}
	assert.Equal(t, expected, actual)
}

func TestWhenConnectionsSharePairs_TheEdgesAreGroupedInFirstSeenOrder(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	connections := []template_model.Connection{
		directConnection("Spawn-A", "Spawn-B"),
		directConnection("Neutral-C", "Spawn-A"),
		directConnection("Spawn-B", "Spawn-A"),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(obstructedManualZones(), connections), config.TopologyRandom, 600)

	// Assert
	ends := make([]data.Vec2[float64], 0, len(layout.Connections))
	for _, connection := range layout.Connections {
		ends = append(ends, connection.End)
	}
	assert.Equal(t,
		[]data.Vec2[float64]{
			layout.Positions["Spawn-B"],
			layout.Positions["Spawn-B"],
			layout.Positions["Spawn-A"],
		},
		ends)
}

func TestWhenAConnectionIsReversed_TheEdgeStartsAtTheCanonicalEndpoint(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	connections := []template_model.Connection{directConnection("Spawn-B", "Spawn-A")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(obstructedManualZones(), connections), config.TopologyRandom, 600)

	// Assert
	require.Len(t, layout.Connections, 1)
	assert.Equal(t, layout.Positions["Spawn-A"], layout.Connections[0].Start)
}

// ── multi-hub edge cases ─────────────────────────────────────────────

func TestWhenZoneConnectsToNoHub_PlacesItAtCanvasCenter(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		namedZone("Hub-A"), namedZone("Hub-B"),
		namedZone("Spawn-A"), namedZone("Neutral-X"),
	}
	connections := []template_model.Connection{directConnection("Hub-A", "Spawn-A")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	assert.Equal(t, data.NewVec2(300.0, 300.0), layout.Positions["Neutral-X"])
}

func TestWhenZoneOnlyPortalsToAHub_PlacesItAtCanvasCenter(t *testing.T) {
	t.Parallel()
	// Arrange - portal connections never count as spokes, so the zone
	// collapses to the canvas center as a straggler.
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		namedZone("Hub-A"), namedZone("Hub-B"),
		namedZone("Spawn-A"), namedZone("Neutral-X"),
	}
	connections := []template_model.Connection{
		directConnection("Hub-A", "Spawn-A"),
		{From: "Hub-B", To: "Neutral-X", ConnectionType: "Portal"},
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	assert.Equal(t, data.NewVec2(300.0, 300.0), layout.Positions["Neutral-X"])
}

func TestWhenHubSpokeConnectionIsDuplicated_PlacesTheSpokeOnce(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		namedZone("Hub-A"), namedZone("Hub-B"),
		namedZone("Spawn-A"), namedZone("Spawn-B"),
	}
	singleConnections := []template_model.Connection{
		directConnection("Hub-A", "Spawn-A"),
		directConnection("Hub-B", "Spawn-B"),
	}
	duplicatedConnections := append(
		[]template_model.Connection{directConnection("Hub-A", "Spawn-A")}, singleConnections...)
	singleLayout := service.BuildPreviewLayout(
		templateWith(zones, singleConnections), config.TopologyRandom, 600)

	// Act
	layout := service.BuildPreviewLayout(
		templateWith(zones, duplicatedConnections), config.TopologyRandom, 600)

	// Assert
	assert.Equal(t, singleLayout.Positions, layout.Positions)
}

// ── zero-angle-zone rotation ─────────────────────────────────────────

func TestWhenZeroAngleZoneIsSet_RotatesThatZoneToFirstRingSlot(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{namedZone("Spawn-A"), namedZone("Spawn-B"), namedZone("Neutral-C")}
	rmgTemplate := &template_model.Template{
		Variants: []template_model.Variant{{
			Zones:       zones,
			Orientation: template_model.Orientation{ZeroAngleZone: "Spawn-B"},
		}},
	}

	// Act
	layout := service.BuildPreviewLayout(rmgTemplate, config.TopologyRandom, 600)

	// Assert
	assert.InDeltaSlice(t,
		[]float64{300.0, 48.0},
		[]float64{layout.Positions["Spawn-B"].X, layout.Positions["Spawn-B"].Y},
		1e-9)
}

// On a 700 px canvas four ring zones keep the largest zone radius (38 px), which
// leaves a ring radius of 350 - 38 - 18 = 294 px around the center (350, 350).
func TestWhenFourZonesShareARing_PlacesThemOnTheExactRingPoints(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	names := []string{"Spawn-A", "Spawn-B", "Neutral-C", "Neutral-D"}
	zones := make([]template_model.Zone, 0, len(names))
	expected := map[string]data.Vec2[float64]{}
	for index, name := range names {
		zones = append(zones, namedZone(name))
		angle := -math.Pi/2.0 + float64(index)*2.0*math.Pi/float64(len(names))
		expected[name] = data.NewVec2(350.0+math.Cos(angle)*294.0, 350.0+math.Sin(angle)*294.0)
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyCircles, layoutSide)

	// Assert
	assert.Equal(t, test_helpers.PositionBitsByName(expected), test_helpers.PositionBitsByName(layout.Positions))
}

func TestWhenAHubJoinsFourRingZones_PlacesThemOnTheExactRingPoints(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	names := []string{"Spawn-A", "Spawn-B", "Neutral-C", "Neutral-D"}
	zones := []template_model.Zone{namedZone("Hub")}
	expected := map[string]data.Vec2[float64]{"Hub": data.NewVec2(350.0, 350.0)}
	for index, name := range names {
		zones = append(zones, namedZone(name))
		angle := -math.Pi/2.0 + float64(index)*2.0*math.Pi/float64(len(names))
		expected[name] = data.NewVec2(350.0+math.Cos(angle)*294.0, 350.0+math.Sin(angle)*294.0)
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyCircles, layoutSide)

	// Assert
	assert.Equal(t, test_helpers.PositionBitsByName(expected), test_helpers.PositionBitsByName(layout.Positions))
}

// Two hubs with two spokes each: the usable half canvas is 350 - 18 = 332 px, the hubs
// sit on a ring of (332 + 3) / (1 + sin(pi/2)) px and the spokes 38 px inside what is left.
func TestWhenTwoHubsCarryTwoSpokesEach_PlacesHubsAndSpokesOnTheExactPolarPoints(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	hubs := []string{"Hub-A", "Hub-B"}
	spokes := [][]string{{"Spawn-A", "Neutral-C"}, {"Spawn-B", "Neutral-D"}}
	var zones []template_model.Zone
	var connections []template_model.Connection
	for hubIndex, hub := range hubs {
		zones = append(zones, namedZone(hub))
		for _, spoke := range spokes[hubIndex] {
			connections = append(connections, directConnection(hub, spoke))
		}
	}
	for _, hubSpokes := range spokes {
		for _, spoke := range hubSpokes {
			zones = append(zones, namedZone(spoke))
		}
	}
	hubRing := (332.0 + 3.0) / (1.0 + math.Sin(math.Pi/float64(len(hubs))))
	spokeRing := 332.0 - hubRing - 38.0
	expected := map[string]data.Vec2[float64]{}
	for hubIndex, hub := range hubs {
		hubAngle := -math.Pi/2.0 + float64(hubIndex)*2.0*math.Pi/float64(len(hubs))
		hubX, hubY := 350.0+math.Cos(hubAngle)*hubRing, 350.0+math.Sin(hubAngle)*hubRing
		expected[hub] = data.NewVec2(hubX, hubY)
		for spokeIndex, spoke := range spokes[hubIndex] {
			angle := hubAngle + float64(spokeIndex)*2.0*math.Pi/float64(len(spokes[hubIndex]))
			expected[spoke] = data.NewVec2(hubX+math.Cos(angle)*spokeRing, hubY+math.Sin(angle)*spokeRing)
		}
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyCircles, layoutSide)

	// Assert
	assert.Equal(t, test_helpers.PositionBitsByName(expected), test_helpers.PositionBitsByName(layout.Positions))
}

// The recorded fingerprints below pin every coordinate bit of a layout whose math
// (ring fitting, relaxation, canvas fitting) is too long to restate as a formula.
func TestWhenCirclesZonesSpanTwoRings_KeepsItsRecordedPositions(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		ringedZone("Spawn-A", 0, 0.12, 0.31),
		ringedZone("Spawn-B", 0, 0.88, 0.27),
		ringedZone("Spawn-C", 0, 0.47, 0.93),
		ringedZone("Neutral-D", 1, 0.41, 0.44),
		ringedZone("Neutral-E", 1, 0.63, 0.58),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologyCircles, layoutSide)

	// Assert
	assert.Equal(t, "6e0e3a080233785ee8f983259696fb05ea6513d154e44e61676a9de4c289f1de",
		test_helpers.PositionFingerprint(layout.Positions))
}

func TestWhenAScatterZoneLiesOnAConnectionLine_KeepsItsRecordedPositions(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.1, 0.5),
		positionedZone("Spawn-B", 0.9, 0.5),
		positionedZone("Neutral-C", 0.5, 0.5),
		positionedZone("Neutral-D", 0.37, 0.81),
	}
	connections := []template_model.Connection{
		directConnection("Spawn-A", "Spawn-B"),
		directConnection("Neutral-D", "Spawn-B"),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, layoutSide)

	// Assert
	assert.Equal(t, "b96ea2553076f706d25ba473f1705913058dbc3db88bca0f4c6c34ec7256d3ed",
		test_helpers.PositionFingerprint(layout.Positions))
}

// Ten zones zigzag across the layout in one chain. Scaled to a readable edge length the
// chain is wider than the canvas, so the final fit shrinks it and the zone radius with it.
func TestWhenAScatterChainOverflowsTheCanvas_KeepsItsRecordedZoneRadius(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	names := []string{
		"Spawn-A", "Neutral-B", "Neutral-C", "Neutral-D", "Neutral-E",
		"Neutral-F", "Neutral-G", "Neutral-H", "Neutral-I", "Spawn-J",
	}
	var zones []template_model.Zone
	var connections []template_model.Connection
	for index, name := range names {
		zones = append(zones, positionedZone(name, 0.05+0.1*float64(index), 0.42+0.17*float64(index%2)))
		if index > 0 {
			connections = append(connections, directConnection(names[index-1], name))
		}
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, layoutSide)

	// Assert
	assert.Equal(t, uint64(0x404168c2bf605bfe), math.Float64bits(layout.ZoneRadius))
}

func TestWhenFixedGeometryZonesAreSpreadUnevenly_KeepsItsRecordedPositions(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.08, 0.21),
		positionedZone("Spawn-B", 0.77, 0.13),
		positionedZone("Neutral-C", 0.5, 0.5),
		positionedZone("Neutral-D", 0.31, 0.92),
		positionedZone("Neutral-E", 0.69, 0.64),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologySquare, layoutSide)

	// Assert
	assert.Equal(t, "479beb3bfafcb799e1cbcc8fa24914b01667d373297a2d8a2d14ffb80184bd19",
		test_helpers.PositionFingerprint(layout.Positions))
}

// Every zone shares one row, so the bounding box has no height and only its width
// decides the scale.
func TestWhenFixedGeometryZonesShareOneRow_KeepsItsRecordedPositions(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.15, 0.4),
		positionedZone("Spawn-B", 0.85, 0.4),
		positionedZone("Neutral-C", 0.43, 0.4),
	}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, nil), config.TopologySquare, layoutSide)

	// Assert
	assert.Equal(t, "d2b9b18c0ffb57b0740db7c34dbcdf9e4028628eee33fba505295940f0b0ba34",
		test_helpers.PositionFingerprint(layout.Positions))
}

// The third zone sits exactly on the only connection line and nothing pushes it away
// first, so it is moved along the line's clockwise normal.
func TestWhenAScatterZoneSitsExactlyOnTheOnlyConnectionLine_KeepsItsRecordedPositions(t *testing.T) {
	t.Parallel()
	// Arrange
	service := preview_service.NewPreviewLayoutService(zone_services.NewZoneTierService())
	zones := []template_model.Zone{
		positionedZone("Spawn-A", 0.1, 0.5),
		positionedZone("Spawn-B", 0.9, 0.5),
		positionedZone("Neutral-C", 0.5, 0.5),
	}
	connections := []template_model.Connection{directConnection("Spawn-A", "Spawn-B")}

	// Act
	layout := service.BuildPreviewLayout(templateWith(zones, connections), config.TopologyRandom, 600)

	// Assert
	assert.Equal(t, "d656ae0eeeb36bbd4ea1de974535e3b5ed581e4faa3986cfa4508f36269af666",
		test_helpers.PositionFingerprint(layout.Positions))
}
