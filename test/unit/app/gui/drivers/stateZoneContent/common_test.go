package stateZoneContent_test

import (
	"github.com/Tariomka/hommoe_custom_templates/app/gui/drivers"
	"github.com/Tariomka/hommoe_custom_templates/internal/dtos"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/mock"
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

// neutralTarget pairs a quality with the list it has to address.
type neutralTarget struct {
	name    string
	quality neutral_zone.Quality
	rows    func(lists *contentLists) *[]editor_state_model.ZoneContentRow
}

func neutralTargets() []neutralTarget {
	return []neutralTarget{
		{
			name:    "Lowest",
			quality: neutral_zone.QualityLowest,
			rows:    func(lists *contentLists) *[]editor_state_model.ZoneContentRow { return &lists.Lowest },
		},
		{
			name:    "Low",
			quality: neutral_zone.QualityLow,
			rows:    func(lists *contentLists) *[]editor_state_model.ZoneContentRow { return &lists.Low },
		},
		{
			name:    "Medium",
			quality: neutral_zone.QualityMedium,
			rows:    func(lists *contentLists) *[]editor_state_model.ZoneContentRow { return &lists.Medium },
		},
		{
			name:    "High",
			quality: neutral_zone.QualityHigh,
			rows:    func(lists *contentLists) *[]editor_state_model.ZoneContentRow { return &lists.High },
		},
		{
			name:    "Highest",
			quality: neutral_zone.QualityHighest,
			rows:    func(lists *contentLists) *[]editor_state_model.ZoneContentRow { return &lists.Hub },
		},
	}
}

// unknownQualities are the qualities that name no tier: the declared unknown
// one and values outside the declared range on either side.
func unknownQualities() map[string]neutral_zone.Quality {
	return map[string]neutral_zone.Quality{
		"WhenQualityIsUnknown":            neutral_zone.QualityUnknown,
		"WhenQualityIsAboveTheHighest":    neutral_zone.QualityHighest + 1,
		"WhenQualityIsBelowTheUnknown":    neutral_zone.QualityUnknown - 1,
		"WhenQualityIsFarOutsideTheRange": neutral_zone.Quality(100),
	}
}

func contentListsOf(state *drivers.State) contentLists {
	data := state.GetStateData()
	return contentLists{
		Player: data.PlayerZoneContentRows,
		Lowest: data.LowestNeutralContentRows,
		Low:    data.LowNeutralContentRows,
		Medium: data.MediumNeutralContentRows,
		High:   data.HighNeutralContentRows,
		Hub:    data.HubZoneContentRows,
	}
}

// newRows returns two rows no other call returns, the first with a guarded rule
// so a test can reach through the rule's pointer.
func newRows() []editor_state_model.ZoneContentRow {
	return []editor_state_model.ZoneContentRow{
		{
			Sid:   gofakeit.LetterN(10),
			Count: gofakeit.Number(1, 3),
			Rules: []editor_state_model.ContentRuleRow{{Name: "Guarded", IsGuarded: new(true)}},
		},
		{Sid: gofakeit.LetterN(10), Count: gofakeit.Number(1, 3), IsMine: true},
	}
}

func newState() *drivers.State {
	return newStateWithHandler(&test_helpers.TemplateHandlerMock{})
}

// newPopulatedState returns a state whose six lists each hold their own rows.
func newPopulatedState() *drivers.State {
	state := newState()
	populate(state)
	return state
}

// newGeneratedState returns a populated state that has generated once, so a
// later change is measured against that generation and flags the document.
func newGeneratedState() *drivers.State {
	handlerMock := &test_helpers.TemplateHandlerMock{}
	template := test_helpers.GetDefaultTemplateModel()
	handlerMock.On("GenerateTemplate", mock.Anything).Return(dtos.TemplateLoadDto{Template: &template}, nil)
	state := newStateWithHandler(handlerMock)
	populate(state)
	state.Generate()
	return state
}

func populate(state *drivers.State) {
	state.UpdateState(func(settings *editor_state_model.EditorState) {
		settings.PlayerZoneContentRows = newRows()
		settings.LowestNeutralContentRows = newRows()
		settings.LowNeutralContentRows = newRows()
		settings.MediumNeutralContentRows = newRows()
		settings.HighNeutralContentRows = newRows()
		settings.HubZoneContentRows = newRows()
	})
}

func newStateWithHandler(handlerMock *test_helpers.TemplateHandlerMock) *drivers.State {
	return drivers.NewUIState(
		handlerMock,
		test_helpers.NewFileSystemHandler(),
		test_helpers.NewRegenerationHandler(),
		false)
}
