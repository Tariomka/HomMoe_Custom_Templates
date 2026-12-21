//go:build integration_test

package integration_test

import (
	"path/filepath"
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers/integration_common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// contentLists is the six zone content row lists of an editor state.
type contentLists struct {
	Player []editor_state_model.ZoneContentRow
	Lowest []editor_state_model.ZoneContentRow
	Low    []editor_state_model.ZoneContentRow
	Medium []editor_state_model.ZoneContentRow
	High   []editor_state_model.ZoneContentRow
	Hub    []editor_state_model.ZoneContentRow
}

// contentTarget is one zone content dialog of the Layout & Zones tab: the
// button that opens it, the title it has to carry and the list it edits.
type contentTarget struct {
	name  string
	title string
	open  func(tab *integration_common.LayoutAndZonesTabHandler) *integration_common.ZoneContentHandler
	rows  func(lists *contentLists) *[]editor_state_model.ZoneContentRow
}

// contentDelta is what one dialog action did to the six lists.
type contentDelta struct {
	Changed []string
	Growth  int
	Unsaved bool
}

func TestWhenAContentButtonIsPressed_TheDialogIsTitledForItsTarget(t *testing.T) {
	t.Parallel()
	for _, target := range contentTargets() {
		t.Run("WhenTheTargetIs"+target.name+"_ItsTitleIsShown", func(t *testing.T) {
			t.Parallel()
			// Arrange
			runner, tab := newContentSession(t, populateContentLists)

			// Act
			target.open(tab)

			// Assert
			assert.Equal(t, target.title, runner.TopDialogTitle())
		})
	}
}

func TestWhenAContentDialogIsOpenedAndClosedUntouched_NothingChanges(t *testing.T) {
	t.Parallel()
	for _, target := range contentTargets() {
		t.Run("WhenTheTargetIs"+target.name+"_TheDocumentStaysSaved", func(t *testing.T) {
			t.Parallel()
			// Arrange
			runner, tab := newContentSession(t, populateContentLists)
			before := contentListsOf(runner.CurrentState())

			// Act
			target.open(tab).Close()

			// Assert
			assert.Equal(t,
				contentDelta{Changed: []string{}},
				contentDeltaBetween(before, contentListsOf(runner.CurrentState()), target, runner.IsUnsaved()))
		})
	}
}

func TestWhenContentIsAdded_OnlyTheTargetListGrows(t *testing.T) {
	t.Parallel()
	for _, target := range contentTargets() {
		t.Run("WhenTheTargetIs"+target.name+"_ItGainsOneRow", func(t *testing.T) {
			t.Parallel()
			// Arrange
			runner, tab := newContentSession(t, populateContentLists)
			before := contentListsOf(runner.CurrentState())
			dialog := target.open(tab)

			// Act
			dialog.AddContent(0)

			// Assert
			assert.Equal(t,
				contentDelta{Changed: []string{target.name}, Growth: 1, Unsaved: true},
				contentDeltaBetween(before, contentListsOf(runner.CurrentState()), target, runner.IsUnsaved()))
		})
	}
}

func TestWhenTheFirstContentRowIsRemoved_OnlyThatRowLeavesTheTargetList(t *testing.T) {
	t.Parallel()
	for _, target := range contentTargets() {
		t.Run("WhenTheTargetIs"+target.name+"_ItKeepsEveryOtherRow", func(t *testing.T) {
			t.Parallel()
			// Arrange
			runner, tab := newContentSession(t, populateContentLists)
			expected := contentListsOf(runner.CurrentState())
			rows := target.rows(&expected)
			require.Greater(t, len(*rows), 1, "precondition: the first row is not the only one")
			*rows = (*rows)[1:]
			dialog := target.open(tab)

			// Act
			dialog.RemoveRow(0)

			// Assert
			assert.Equal(t, expected, contentListsOf(runner.CurrentState()))
		})
	}
}

func TestWhenManageRulesIsCancelled_NoRuleReachesTheState(t *testing.T) {
	t.Parallel()
	for _, target := range contentTargets() {
		t.Run("WhenTheTargetIs"+target.name+"_ItsRowsStayAsTheyWere", func(t *testing.T) {
			t.Parallel()
			// Arrange
			runner, tab := newContentSession(t, populateContentLists)
			before := contentListsOf(runner.CurrentState())
			rules := target.open(tab).OpenRules(0).AddOrUpdateRule()

			// Act
			rules.Cancel()

			// Assert
			assert.Equal(t, before, contentListsOf(runner.CurrentState()))
		})
	}
}

func TestWhenManageRulesIsApplied_TheRuleIsAddedToTheTargetRow(t *testing.T) {
	t.Parallel()
	for _, target := range contentTargets() {
		t.Run("WhenTheTargetIs"+target.name+"_ItsFirstRowGainsTheRule", func(t *testing.T) {
			t.Parallel()
			// Arrange
			runner, tab := newContentSession(t, populateContentLists)
			expected := contentListsOf(runner.CurrentState())
			firstRow := &(*target.rows(&expected))[0]
			roadRule := editor_state_model.ContentRuleRow{Name: "Distance to road", DistanceName: "Next To"}
			require.NotContains(t, firstRow.Rules, roadRule, "precondition: the rule is not on the row yet")
			firstRow.Rules = append(firstRow.Rules, roadRule)
			rules := target.open(tab).OpenRules(0).AddOrUpdateRule()

			// Act
			rules.Apply()

			// Assert
			assert.Equal(t, expected, contentListsOf(runner.CurrentState()))
		})
	}
}

func TestWhenAContentDialogIsClosedAfterAnEdit_TheEditIsKept(t *testing.T) {
	t.Parallel()
	for _, target := range contentTargets() {
		t.Run("WhenTheTargetIs"+target.name+"_TheAddedRowSurvives", func(t *testing.T) {
			t.Parallel()
			// Arrange
			runner, tab := newContentSession(t, populateContentLists)
			dialog := target.open(tab).AddContent(0)
			edited := contentListsOf(runner.CurrentState())

			// Act
			dialog.Close()

			// Assert
			assert.Equal(t, edited, contentListsOf(runner.CurrentState()))
		})
	}
}

// Reset to default is the only thing that tells the Player dialog apart from
// the others: it restores the seeded rows there and clears the list elsewhere.
func TestWhenAContentDialogIsReset_TheTargetListGoesBackToItsDefault(t *testing.T) {
	t.Parallel()
	for _, target := range contentTargets() {
		t.Run("WhenTheTargetIs"+target.name+"_OnlyItsDefaultRemains", func(t *testing.T) {
			t.Parallel()
			// Arrange
			runner, tab := newContentSession(t, populateContentLists)
			expected := contentListsOf(runner.CurrentState())
			*target.rows(&expected) = nil
			expected.Player = editor_state_model.GetDefaultPlayerZoneContentRows()
			dialog := target.open(tab).AddContent(0)

			// Act
			dialog.ResetToDefault()

			// Assert
			assert.Equal(t, expected, contentListsOf(runner.CurrentState()))
		})
	}
}

// The dialog keeps its rows grouped by its own sections, so rows stored in any
// other order are rewritten by the first frame that draws them.
func TestWhenStoredRowsAreOutOfSectionOrder_OpeningTheDialogRegroupsThem(t *testing.T) {
	t.Parallel()
	// Arrange
	treasure := editor_state_model.ZoneContentRow{Sid: "pandora_box", Count: 1}
	mine := editor_state_model.ZoneContentRow{Sid: "mine_wood", Count: 1, IsMine: true}
	runner, tab := newContentSession(t, func(state *editor_state_model.EditorState) {
		populateContentLists(state)
		state.LowestNeutralContentRows = []editor_state_model.ZoneContentRow{treasure, mine}
	})

	// Act
	tab.OpenNeutralZoneContent(neutral_zone.QualityLowest)

	// Assert
	assert.Equal(t,
		[]editor_state_model.ZoneContentRow{mine, treasure},
		runner.CurrentState().LowestNeutralContentRows)
}

func contentTargets() []contentTarget {
	neutral := func(quality neutral_zone.Quality) func(
		tab *integration_common.LayoutAndZonesTabHandler) *integration_common.ZoneContentHandler {
		return func(tab *integration_common.LayoutAndZonesTabHandler) *integration_common.ZoneContentHandler {
			return tab.OpenNeutralZoneContent(quality)
		}
	}
	return []contentTarget{
		{
			name:  "Player",
			title: "Zone Content: Player",
			open: func(tab *integration_common.LayoutAndZonesTabHandler) *integration_common.ZoneContentHandler {
				return tab.OpenPlayerZoneContent()
			},
			rows: func(lists *contentLists) *[]editor_state_model.ZoneContentRow { return &lists.Player },
		},
		{
			name:  "LowestNeutral",
			title: "Zone Content: Lowest Neutral",
			open:  neutral(neutral_zone.QualityLowest),
			rows:  func(lists *contentLists) *[]editor_state_model.ZoneContentRow { return &lists.Lowest },
		},
		{
			name:  "LowNeutral",
			title: "Zone Content: Low Neutral",
			open:  neutral(neutral_zone.QualityLow),
			rows:  func(lists *contentLists) *[]editor_state_model.ZoneContentRow { return &lists.Low },
		},
		{
			name:  "MediumNeutral",
			title: "Zone Content: Medium Neutral",
			open:  neutral(neutral_zone.QualityMedium),
			rows:  func(lists *contentLists) *[]editor_state_model.ZoneContentRow { return &lists.Medium },
		},
		{
			name:  "HighNeutral",
			title: "Zone Content: High Neutral",
			open:  neutral(neutral_zone.QualityHigh),
			rows:  func(lists *contentLists) *[]editor_state_model.ZoneContentRow { return &lists.High },
		},
		{
			name:  "Hub",
			title: "Zone Content: Hub",
			open:  neutral(neutral_zone.QualityHighest),
			rows:  func(lists *contentLists) *[]editor_state_model.ZoneContentRow { return &lists.Hub },
		},
	}
}

func contentListsOf(state editor_state_model.EditorState) contentLists {
	return contentLists{
		Player: state.PlayerZoneContentRows,
		Lowest: state.LowestNeutralContentRows,
		Low:    state.LowNeutralContentRows,
		Medium: state.MediumNeutralContentRows,
		High:   state.HighNeutralContentRows,
		Hub:    state.HubZoneContentRows,
	}
}

// contentDeltaBetween names the lists that differ between before and after and
// measures how much the target's list grew.
func contentDeltaBetween(before, after contentLists, target contentTarget, unsaved bool) contentDelta {
	delta := contentDelta{
		Changed: []string{},
		Growth:  len(*target.rows(&after)) - len(*target.rows(&before)),
		Unsaved: unsaved,
	}
	for _, candidate := range contentTargets() {
		if !assert.ObjectsAreEqual(*candidate.rows(&before), *candidate.rows(&after)) {
			delta.Changed = append(delta.Changed, candidate.name)
		}
	}

	return delta
}

// populateContentLists gives every neutral tier and the Hub two rows, starting
// with one no other list starts with, in the order the dialog itself keeps rows in, on a topology and
// in a mode that show all six content buttons. A getter wired to the wrong
// tier would then show, and write back, another tier's row.
func populateContentLists(state *editor_state_model.EditorState) {
	state.TemplateName = "Zone Content Flows"
	state.Topology = config.TopologyGeometricHub
	state.AdvancedMode = true
	state.LowestNeutralContentRows = newMineRows("mine_wood", "mine_ore")
	state.LowNeutralContentRows = newMineRows("mine_ore", "mine_gold")
	state.MediumNeutralContentRows = newMineRows("mine_gold", "mine_crystals")
	state.HighNeutralContentRows = newMineRows("mine_crystals", "mine_mercury")
	state.HubZoneContentRows = newMineRows("mine_mercury", "mine_gemstones")
}

func newMineRows(sids ...string) []editor_state_model.ZoneContentRow {
	rows := make([]editor_state_model.ZoneContentRow, 0, len(sids))
	for _, sid := range sids {
		rows = append(rows, editor_state_model.ZoneContentRow{Sid: sid, Count: 1, IsMine: true})
	}

	return rows
}

// newContentSession opens a window on a saved document holding the state
// populate describes, with the Layout & Zones tab selected. Choosing a topology
// or switching to advanced zone control through the window would flag the
// document, so both come from the file, and the document is saved once more
// after the first frames so that it starts out clean.
func newContentSession(
	t *testing.T,
	populate func(state *editor_state_model.EditorState),
) (*integration_common.AppRunner, *integration_common.LayoutAndZonesTabHandler) {
	t.Helper()
	author := newUIState()
	author.UpdateState(populate)
	author.SaveStateToFile(filepath.Join(t.TempDir(), "content.gen.json"))
	message, isError := author.GetStatus()
	require.False(t, isError, message)

	runner := integration_common.NewAppRunner(t)
	tab := integration_common.NewHandler(runner).LoadFile(author.GetCurrentPath()).ClickLayoutAndZonesTab()
	runner.NextFrame()
	runner.SaveStateToFile(filepath.Join(t.TempDir(), "session.gen.json"))
	runner.NextFrame()
	require.False(t, runner.IsUnsaved(), "precondition: the document starts out saved")
	return runner, tab
}
