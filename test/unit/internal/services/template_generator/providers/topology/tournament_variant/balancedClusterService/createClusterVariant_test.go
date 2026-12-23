package balancedClusterService_test

import (
	"strings"
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/template_generator/providers/topology/tournament_variant"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWhenPlayerHasFourNeutralPlans_CreatesSpawnPlusNeutralZones(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := config.NewGeneratorConfig()
	neutralZones := newFourNeutralPlans()
	tuning := test_helpers.NewGenerationTuning(configuration, 5)
	service := tournament_variant.NewBalancedClusterService(test_helpers.NewZoneFactories())

	// Act
	zones, _ := service.CreateClusterVariant(*configuration, tuning, neutralZones, neutralZones, 0, "A")

	// Assert
	assert.Len(t, zones, 5)
}

func TestWhenClusterIsBuilt_EveryZoneReceivesGeneratorAndManualPositions(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := config.NewGeneratorConfig()
	neutralZones := newFourNeutralPlans()
	tuning := test_helpers.NewGenerationTuning(configuration, 5)
	service := tournament_variant.NewBalancedClusterService(test_helpers.NewZoneFactories())

	// Act
	zones, _ := service.CreateClusterVariant(*configuration, tuning, neutralZones, neutralZones, 0, "A")

	// Assert
	positioned := 0
	for _, zone := range zones {
		if zone.GeneratorPosition != nil && zone.ManualPosition != nil && zone.GeneratorRing != nil {
			positioned++
		}
	}
	assert.Equal(t, len(zones), positioned)
}

func TestWhenFirstPlayerClusterIsBuilt_AllZonePositionsStayInLeftHalf(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := config.NewGeneratorConfig()
	neutralZones := newFourNeutralPlans()
	tuning := test_helpers.NewGenerationTuning(configuration, 5)
	service := tournament_variant.NewBalancedClusterService(test_helpers.NewZoneFactories())

	// Act
	zones, _ := service.CreateClusterVariant(*configuration, tuning, neutralZones, neutralZones, 0, "A")

	// Assert
	inLeftHalf := 0
	for _, zone := range zones {
		if zone.GeneratorPosition.X < 0.5 {
			inLeftHalf++
		}
	}
	assert.Equal(t, len(zones), inLeftHalf)
}

func TestWhenSecondPlayerClusterIsBuilt_AllZonePositionsStayInRightHalf(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := config.NewGeneratorConfig()
	neutralZones := newFourNeutralPlans()
	tuning := test_helpers.NewGenerationTuning(configuration, 5)
	service := tournament_variant.NewBalancedClusterService(test_helpers.NewZoneFactories())

	// Act
	zones, _ := service.CreateClusterVariant(*configuration, tuning, neutralZones, neutralZones, 1, "B")

	// Assert
	inRightHalf := 0
	for _, zone := range zones {
		if zone.GeneratorPosition.X > 0.5 {
			inRightHalf++
		}
	}
	assert.Equal(t, len(zones), inRightHalf)
}

func TestWhenConnectionsAreBuilt_BalancedConnectionsCarryClusterPrefix(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := config.NewGeneratorConfig()
	neutralZones := newFourNeutralPlans()
	tuning := test_helpers.NewGenerationTuning(configuration, 5)
	service := tournament_variant.NewBalancedClusterService(test_helpers.NewZoneFactories())

	// Act
	_, connections := service.CreateClusterVariant(*configuration, tuning, neutralZones, neutralZones, 0, "A")

	// Assert
	assert.NotZero(t, countWithPrefix(connections, "TBal-"))
}

func TestWhenClusterIsBuilt_EveryConnectionReferencesExistingZones(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := config.NewGeneratorConfig()
	neutralZones := newFourNeutralPlans()
	tuning := test_helpers.NewGenerationTuning(configuration, 5)
	service := tournament_variant.NewBalancedClusterService(test_helpers.NewZoneFactories())

	// Act
	zones, connections := service.CreateClusterVariant(*configuration, tuning, neutralZones, neutralZones, 0, "A")

	// Assert
	zoneNames := map[string]bool{}
	for _, zone := range zones {
		zoneNames[zone.Name] = true
	}
	var dangling []string
	for _, connection := range connections {
		if !zoneNames[connection.From] || !zoneNames[connection.To] {
			dangling = append(dangling, connection.Name)
		}
	}
	assert.Empty(t, dangling)
}

func TestWhenClusterIsBuilt_AllZonesFormSingleConnectedComponent(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := config.NewGeneratorConfig()
	neutralZones := newFourNeutralPlans()
	tuning := test_helpers.NewGenerationTuning(configuration, 5)
	service := tournament_variant.NewBalancedClusterService(test_helpers.NewZoneFactories())

	// Act
	zones, connections := service.CreateClusterVariant(*configuration, tuning, neutralZones, neutralZones, 0, "A")

	// Assert
	parent := map[string]string{}
	var find func(name string) string
	find = func(name string) string {
		if parent[name] != name {
			parent[name] = find(parent[name])
		}
		return parent[name]
	}
	for _, zone := range zones {
		parent[zone.Name] = zone.Name
	}
	for _, connection := range connections {
		if _, ok := parent[connection.From]; !ok {
			continue
		}
		if _, ok := parent[connection.To]; !ok {
			continue
		}
		rootFrom, rootTo := find(connection.From), find(connection.To)
		if rootFrom != rootTo {
			parent[rootFrom] = rootTo
		}
	}
	components := map[string]bool{}
	for _, zone := range zones {
		components[find(zone.Name)] = true
	}
	assert.Len(t, components, 1)
}

// The first player fills the left half and the second is its mirror image on both
// axes, so the two recorded figures pin the scaling, the centering and the mirror.
func TestWhenAClusterIsBuiltForEitherPlayer_KeepsItsRecordedPositions(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name        string
		playerIndex int
		fingerprint string
	}{
		{name: "FirstPlayer", playerIndex: 0,
			fingerprint: "4c6982919df613ddc3002de23c9d3753c2fb999617ea32f54e3beb15c67a40db"},
		{name: "SecondPlayer", playerIndex: 1,
			fingerprint: "8f8628ae5d1dca096546253e642e60cab9e7595a3b324d70d7446109affcd991"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name+"_KeepsItsRecordedPositions", func(t *testing.T) {
			t.Parallel()
			// Arrange
			configuration := config.NewGeneratorConfig()
			neutralZones := newFourNeutralPlans()
			tuning := test_helpers.NewGenerationTuning(configuration, 5)
			service := tournament_variant.NewBalancedClusterService(test_helpers.NewZoneFactories())

			// Act
			zones, _ := service.CreateClusterVariant(
				*configuration, tuning, neutralZones, neutralZones, testCase.playerIndex, "A")

			// Assert
			assert.Equal(t, testCase.fingerprint,
				test_helpers.PositionFingerprint(test_helpers.GeneratorPositions(zones)))
		})
	}
}

// A lone spawn zone has no span to scale, so it lands on the exact center of the
// first player's half: x halfway between 0.03 and 0.43, y at 0.5.
func TestWhenTheClusterHoldsOnlyTheSpawnZone_PlacesItOnTheExactHalfCenter(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := config.NewGeneratorConfig()
	tuning := test_helpers.NewGenerationTuning(configuration, 1)
	service := tournament_variant.NewBalancedClusterService(test_helpers.NewZoneFactories())
	leftEdge, rightEdge := 0.03, 0.43
	expected := data.NewVec2((leftEdge+rightEdge)/2.0, 0.5)

	// Act
	zones, _ := service.CreateClusterVariant(
		*configuration, tuning, neutral_zone.Plans{}, neutral_zone.Plans{}, 0, "A")

	// Assert
	require.Len(t, zones, 1)
	assert.Equal(t, test_helpers.PositionBits(expected), test_helpers.PositionBits(*zones[0].GeneratorPosition))
}

// Two rings of four zones each: every ring links its angular neighbours and every zone
// links to the angularly nearest zone of the next ring. Both depend on the zones' angles
// around the layout center, so an angle that moves past another changes the recorded set.
func TestWhenTwoTiersHoldFourZonesEach_KeepsItsRecordedRingAndCrossRingConnections(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := config.NewGeneratorConfig()
	neutralZones := newTwoRingNeutralPlans()
	tuning := test_helpers.NewGenerationTuning(configuration, 9)
	service := tournament_variant.NewBalancedClusterService(test_helpers.NewZoneFactories())
	expected := []string{
		"TBal-A-C", "TBal-A-E", "TBal-A-F", "TBal-A-D", "TBal-G-I", "TBal-G-C", "TBal-G-H", "TBal-I-E", "TBal-I-J",
		"TBal-C-E", "TBal-C-D", "TBal-C-H", "TBal-E-F", "TBal-F-D", "TBal-F-J", "TBal-D-J", "TBal-D-H", "TBal-J-H",
	}

	// Act
	_, connections := service.CreateClusterVariant(*configuration, tuning, neutralZones, neutralZones, 0, "A")

	// Assert
	names := make([]string, 0, len(connections))
	for _, connection := range connections {
		names = append(names, connection.Name)
	}
	assert.Equal(t, expected, names)
}

func countWithPrefix(connections []template_model.Connection, prefix string) int {
	count := 0
	for _, connection := range connections {
		if strings.HasPrefix(connection.Name, prefix) {
			count++
		}
	}
	return count
}

func newFourNeutralPlans() neutral_zone.Plans {
	neutralZones := neutral_zone.Plans{}
	neutralZones.AddPlan("C", neutral_zone.QualityLow, 0)
	neutralZones.AddPlan("D", neutral_zone.QualityMedium, 1)
	neutralZones.AddPlan("E", neutral_zone.QualityMedium, 1)
	neutralZones.AddPlan("F", neutral_zone.QualityHigh, 1)
	return neutralZones
}

func newTwoRingNeutralPlans() neutral_zone.Plans {
	neutralZones := neutral_zone.Plans{}
	for _, label := range []string{"C", "D", "E", "F"} {
		neutralZones.AddPlan(label, neutral_zone.QualityLow, 0)
	}
	for _, label := range []string{"G", "H", "I", "J"} {
		neutralZones.AddPlan(label, neutral_zone.QualityMedium, 1)
	}
	return neutralZones
}
