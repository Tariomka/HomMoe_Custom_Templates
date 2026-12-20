package layoutPanel_test

import (
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/panels/layout_panel"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers"
	"github.com/brianvoe/gofakeit/v7"
)

// sectionCase names one group of Layout & Zones tab controls and moves every
// state value behind it away from its default.
type sectionCase struct {
	name   string
	change func(state *editor_state_model.EditorState)
}

// The zone sizes are picked from the values the float32 sliders reproduce
// exactly, so a round trip can be compared for equality.
func sectionCases() []sectionCase {
	return []sectionCase{
		{name: "WhenTheTopologyDiffers_ItIsKept", change: func(state *editor_state_model.EditorState) {
			state.Topology = config.TopologyCross
		}},
		{name: "WhenConnectivityDiffers_ItIsKept", change: func(state *editor_state_model.EditorState) {
			state.GenerateRoads = false
			state.RandomPortals = true
			state.MaxPortalConnections = gofakeit.Number(1, 31)
			state.SpawnRemoteFootholds = false
			state.RemoteFootholdCount = gofakeit.Number(2, 4)
			state.NoDirectPlayerConn = true
			state.MatchPlayerCastleFactions = false
			state.SpawnAbandonedOutposts = true
			state.AbandonedOutpostCount = gofakeit.Number(2, 4)
		}},
		{name: "WhenZoneSizesDiffer_TheyAreKept", change: func(state *editor_state_model.EditorState) {
			state.PlayerZoneSize = 0.875
			state.NeutralZoneSize = 1.625
			state.HubZoneSize = 1.25
		}},
		{name: "WhenDifficultyAndDensityDiffer_TheyAreKept", change: func(state *editor_state_model.EditorState) {
			state.ResourceDensityPercent = gofakeit.Number(25, 99)
			state.StructureDensityPercent = gofakeit.Number(101, 200)
			state.NeutralStackStrengthPercent = gofakeit.Number(25, 99)
			state.BorderGuardStrengthPercent = gofakeit.Number(101, 200)
			state.GuardRandomization = 0.25
		}},
		{name: "WhenSimpleZoneCountsDiffer_TheyAreKept", change: func(state *editor_state_model.EditorState) {
			state.PlayerOwnedCastles = gofakeit.Number(1, 4)
			state.PlayerZoneCastles = gofakeit.Number(1, 4)
			state.NeutralZoneCount = gofakeit.Number(1, 16)
			state.NeutralZoneCastles = gofakeit.Number(2, 4)
		}},
		{name: "WhenTiersAscend_EachTierKeepsItsOwnValues", change: func(state *editor_state_model.EditorState) {
			state.AdvancedMode = true
			setTiers(state, [4][3]int{{1, 2, 1}, {3, 4, 2}, {5, 6, 3}, {7, 8, 4}})
		}},
		{name: "WhenTiersDescend_EachTierKeepsItsOwnValues", change: func(state *editor_state_model.EditorState) {
			state.AdvancedMode = true
			setTiers(state, [4][3]int{{8, 7, 4}, {6, 5, 3}, {4, 3, 2}, {2, 1, 1}})
		}},
		{name: "WhenHubCastlesDiffer_TheyAreKept", change: func(state *editor_state_model.EditorState) {
			state.HubZoneCastles = gofakeit.Number(1, 4)
		}},
	}
}

// setTiers writes the no-castle count, with-castle count and castles per zone
// of the Lowest, Low, Medium and High tiers, in that order.
func setTiers(state *editor_state_model.EditorState, tiers [4][3]int) {
	state.NeutralLowestNoCastleCount = tiers[0][0]
	state.NeutralLowestCastleCount = tiers[0][1]
	state.NeutralLowestCastlesPerZone = tiers[0][2]
	state.NeutralLowNoCastleCount = tiers[1][0]
	state.NeutralLowCastleCount = tiers[1][1]
	state.NeutralLowCastlesPerZone = tiers[1][2]
	state.NeutralMediumNoCastleCount = tiers[2][0]
	state.NeutralMediumCastleCount = tiers[2][1]
	state.NeutralMediumCastlesPerZone = tiers[2][2]
	state.NeutralHighNoCastleCount = tiers[3][0]
	state.NeutralHighCastleCount = tiers[3][1]
	state.NeutralHighCastlesPerZone = tiers[3][2]
}

func newState() *drivers.State {
	return drivers.NewUIState(
		&test_helpers.TemplateHandlerMock{},
		test_helpers.NewFileSystemHandler(),
		test_helpers.NewRegenerationHandler(),
		false)
}

func newPanel(state *drivers.State) *layout_panel.LayoutPanel {
	handler := &test_helpers.TemplateHandlerMock{}
	return layout_panel.NewLayoutPanel(state, handler, handler, handler)
}

// settledDefaults returns the default state as the panel itself writes it: the
// default guard randomization is not a value a float32 slider holds exactly, so
// the first save rounds it once.
func settledDefaults() editor_state_model.EditorState {
	state := newState()
	newPanel(state).SaveToState()
	return state.GetStateData()
}

// overwriteState replaces the whole editor state the driver holds.
func overwriteState(state *drivers.State, replacement editor_state_model.EditorState) {
	state.UpdateState(func(current *editor_state_model.EditorState) { *current = replacement.Clone() })
}
