package bonusesPanel_test

import (
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/panels/bonuses_panel"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers"
	"github.com/brianvoe/gofakeit/v7"
)

// sectionCase names one list of the Bonuses & Bans tab and fills it.
type sectionCase struct {
	name   string
	change func(state *editor_state_model.EditorState)
}

func sectionCases() []sectionCase {
	return []sectionCase{
		{name: "WhenStartBonusesExist_TheyAreKeptInOrder", change: func(state *editor_state_model.EditorState) {
			state.Bonuses = []config.BonusEntry{
				{PresetType: config.BonusStartingGold, Param: gofakeit.DigitN(4)},
				{
					PresetType:     config.BonusSpell,
					ReceiverFilter: "all_heroes",
					Param:          gofakeit.LetterN(8),
					Param2:         "1",
				},
			}
		}},
		{name: "WhenBannedItemsExist_TheyAreKeptInOrder", change: func(state *editor_state_model.EditorState) {
			state.BannedItems = []config.BanEntry{{Sid: gofakeit.LetterN(8)}, {Sid: gofakeit.LetterN(9)}}
		}},
		{name: "WhenBannedSpellsExist_TheyAreKeptInOrder", change: func(state *editor_state_model.EditorState) {
			state.BannedMagics = []config.BanEntry{{Sid: gofakeit.LetterN(8)}, {Sid: gofakeit.LetterN(9)}}
		}},
		{name: "WhenValueOverridesExist_TheyAreKeptInOrder", change: func(state *editor_state_model.EditorState) {
			state.ValueOverrides = []config.ValueOverrideEntry{
				{Sid: gofakeit.LetterN(8), GuardValue: gofakeit.Number(1, 90_000)},
				{Sid: gofakeit.LetterN(9), GuardValue: gofakeit.Number(1, 90_000)},
			}
		}},
	}
}

func newState() *drivers.State {
	return drivers.NewUIState(
		&test_helpers.TemplateHandlerMock{},
		test_helpers.NewFileSystemHandler(),
		test_helpers.NewRegenerationHandler(),
		false)
}

func newPanel(state *drivers.State) *bonuses_panel.BonusesPanel {
	return bonuses_panel.NewBonusesPanel(state, &test_helpers.TemplateHandlerMock{})
}

// overwriteState replaces the whole editor state the driver holds.
func overwriteState(state *drivers.State, replacement editor_state_model.EditorState) {
	state.UpdateState(func(current *editor_state_model.EditorState) { *current = replacement.Clone() })
}
