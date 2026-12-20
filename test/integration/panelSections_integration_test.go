package integration_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/interfaces"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/panels"
	"github.com/Tariomka/hommoe_custom_templates/internal/composition"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// panelSectionCase names one section of the editor tabs and moves the state
// values behind it away from their defaults, to values the production
// validator accepts as they are.
type panelSectionCase struct {
	name   string
	change func(state *editor_state_model.EditorState)
}

// A section that fails to load a value would save its stale widget over the
// state, and one that fails to save it would leave the reset default behind.
func TestWhenASectionIsReloadedAndTheStateReset_TheNextFrameRestoresIt(t *testing.T) {
	t.Parallel()
	for _, section := range panelSectionCases() {
		t.Run(section.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			state, saveFrame, loadPanels := newPanelSession()
			saveFrame()
			settled := state.GetStateData()
			state.UpdateState(section.change)
			expected := state.GetStateData()
			require.NotEqual(t, expected, settled, "precondition: the validator kept the section's values")
			loadPanels()
			state.Reset()

			// Act
			saveFrame()

			// Assert
			assert.Equal(t, expected, state.GetStateData())
		})
	}
}

func panelSectionCases() []panelSectionCase {
	victories := constants.GetVictoryConditionValues()
	return []panelSectionCase{
		{
			name: "WhenTemplateSettingsDiffer_TheySurviveTheNextFrame",
			change: func(state *editor_state_model.EditorState) {
				state.TemplateName = "Section Round Trip"
				state.PlayerCount = 6
				state.ExperimentalMapSizes = true
				state.MapSize = 320
			},
		},
		{
			name: "WhenHeroRestrictionsDiffer_TheySurviveTheNextFrame",
			change: func(state *editor_state_model.EditorState) {
				state.GameMode = constants.GetGameModes()[1]
				state.HeroCountMin = 5
				state.HeroCountMax = 11
				state.HeroCountIncrement = 3
			},
		},
		{
			name: "WhenExperienceRulesDiffer_TheySurviveTheNextFrame",
			change: func(state *editor_state_model.EditorState) {
				state.FactionLawXpPercent = 150
				state.AstrologyXpPercent = 60
			},
		},
		{
			name: "WhenVictoryConditionsDiffer_TheySurviveTheNextFrame",
			change: func(state *editor_state_model.EditorState) {
				state.VictoryCondition = victories.LostStartingCity.ID
				state.LostStartCity = true
				state.LostStartCityDay = 9
				state.LostStartHero = true
				state.CityHold = true
				state.CityHoldDays = 12
				state.GladiatorArena = true
				state.GladiatorArenaDaysDelayStart = 45
				state.GladiatorArenaCountDay = 8
			},
		},
		{
			name: "WhenTournamentOptionsDiffer_TheySurviveTheNextFrame",
			change: func(state *editor_state_model.EditorState) {
				state.VictoryCondition = victories.Tournament.ID
				state.Tournament = true
				state.TournamentFirstTournamentDay = 20
				state.TournamentInterval = 10
				state.TournamentPointsToWin = 5
				state.TournamentSaveArmy = false
			},
		},
		{
			name: "WhenTheTopologyDiffers_ItSurvivesTheNextFrame",
			change: func(state *editor_state_model.EditorState) {
				state.Topology = config.TopologyCross
			},
		},
		{
			name: "WhenConnectivityDiffers_ItSurvivesTheNextFrame",
			change: func(state *editor_state_model.EditorState) {
				state.GenerateRoads = false
				state.RandomPortals = true
				state.MaxPortalConnections = 12
				state.SpawnRemoteFootholds = false
				state.RemoteFootholdCount = 3
				state.NoDirectPlayerConn = true
				state.MatchPlayerCastleFactions = false
				state.SpawnAbandonedOutposts = true
				state.AbandonedOutpostCount = 4
			},
		},
		{
			name: "WhenZoneSizesDiffer_TheySurviveTheNextFrame",
			change: func(state *editor_state_model.EditorState) {
				state.Topology = config.TopologyGeometricHub
				state.PlayerZoneSize = 0.875
				state.NeutralZoneSize = 1.625
				state.HubZoneSize = 1.25
			},
		},
		{
			name: "WhenDifficultyAndDensityDiffer_TheySurviveTheNextFrame",
			change: func(state *editor_state_model.EditorState) {
				state.ResourceDensityPercent = 60
				state.StructureDensityPercent = 140
				state.NeutralStackStrengthPercent = 75
				state.BorderGuardStrengthPercent = 180
				state.GuardRandomization = 0.25
			},
		},
		{
			name: "WhenSimpleZoneCountsDiffer_TheySurviveTheNextFrame",
			change: func(state *editor_state_model.EditorState) {
				state.PlayerOwnedCastles = 2
				state.PlayerZoneCastles = 3
				state.NeutralZoneCount = 7
				state.NeutralZoneCastles = 4
			},
		},
		// The production validator clears the neutral counts the current mode does
		// not use, so the simple and the advanced counts need a case each.
		{
			name: "WhenAdvancedTiersDiffer_EachTierSurvivesTheNextFrame",
			change: func(state *editor_state_model.EditorState) {
				state.AdvancedMode = true
				state.NeutralLowestNoCastleCount, state.NeutralLowestCastleCount = 1, 2
				state.NeutralLowNoCastleCount, state.NeutralLowCastleCount = 3, 4
				state.NeutralMediumNoCastleCount, state.NeutralMediumCastleCount = 5, 6
				state.NeutralHighNoCastleCount, state.NeutralHighCastleCount = 7, 8
				state.NeutralLowestCastlesPerZone = 4
				state.NeutralLowCastlesPerZone = 3
				state.NeutralMediumCastlesPerZone = 2
				state.NeutralHighCastlesPerZone = 3
			},
		},
		{
			name: "WhenHubSettingsDiffer_TheySurviveTheNextFrame",
			change: func(state *editor_state_model.EditorState) {
				state.Topology = config.TopologyGeometricHub
				state.AdvancedMode = true
				state.HubZoneCastles = 3
			},
		},
		{
			name: "WhenStartBonusesExist_TheySurviveTheNextFrame",
			change: func(state *editor_state_model.EditorState) {
				state.Bonuses = []config.BonusEntry{
					{PresetType: config.BonusStartingGold, ReceiverFilter: "start_hero", Param: "5000"},
					{PresetType: config.BonusMovementBonus, ReceiverFilter: "all_heroes", Param: "10"},
				}
			},
		},
		{
			name: "WhenBansAndOverridesExist_TheySurviveTheNextFrame",
			change: func(state *editor_state_model.EditorState) {
				items := constants.GetBannableItemsWithExclusions(nil)
				spells := constants.GetKnownSpellsWithExclusions(nil)
				overrides := constants.GetValueOverrideSidsWithExclusions(nil)
				state.BannedItems = []config.BanEntry{{Sid: items[1].Sid}, {Sid: items[0].Sid}}
				state.BannedMagics = []config.BanEntry{{Sid: spells[1].Sid}, {Sid: spells[0].Sid}}
				state.ValueOverrides = []config.ValueOverrideEntry{{Sid: overrides[0], GuardValue: 12_345}}
			},
		},
	}
}

// newPanelSession builds a driver on the application's own object graph, with
// the three editor panels bound to it the way editor.Window wires them. It
// returns the window's per-frame save and its panel reload.
func newPanelSession() (state *drivers.State, saveFrame func(), loadPanels func()) {
	backend := composition.InitializeGuiHandler()
	state = drivers.NewUIState(
		backend,
		composition.InitializeFileSystemHandler(),
		composition.InitializeRegenerationHandler(),
		false)
	editorPanels := []interfaces.IPanel{
		panels.NewGeneralPanel(state),
		panels.NewLayoutPanel(state, backend, backend, backend),
		panels.NewBonusesPanel(state, backend),
	}
	saveFrame = func() {
		for _, panel := range editorPanels {
			panel.SaveToState()
		}
	}
	loadPanels = func() {
		for _, panel := range editorPanels {
			panel.LoadFromState()
		}
	}
	return state, saveFrame, loadPanels
}
