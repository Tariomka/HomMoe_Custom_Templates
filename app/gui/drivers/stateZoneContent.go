package drivers

import (
	"github.com/Tariomka/hommoe_custom_templates/internal/models/editor_state_model"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
)

// GetPlayerContentRows returns a copy of the player zones' content rows.
func (this *State) GetPlayerContentRows() []editor_state_model.ZoneContentRow {
	settings := this.innerState.GetCurrentSettings()
	return settings.PlayerZoneContentRows
}

// SetPlayerContentRows replaces the player zones' content rows with a copy of rows.
func (this *State) SetPlayerContentRows(rows []editor_state_model.ZoneContentRow) {
	copied := editor_state_model.CloneZoneContentRows(rows)
	this.UpdateState(func(settings *editor_state_model.EditorState) { settings.PlayerZoneContentRows = copied })
}

// GetNeutralContentRows returns a copy of the content rows of the neutral zones
// of the given quality; the highest quality addresses the Hub. A quality that
// names no tier has no rows.
func (this *State) GetNeutralContentRows(quality neutral_zone.Quality) []editor_state_model.ZoneContentRow {
	settings := this.innerState.GetCurrentSettings()
	rows := getNeutralContentRows(&settings, quality)
	if rows == nil {
		return nil
	}

	return *rows
}

// SetNeutralContentRows replaces the content rows of the neutral zones of the
// given quality with a copy of rows; the highest quality addresses the Hub. A
// quality that names no tier leaves the state as it is.
func (this *State) SetNeutralContentRows(quality neutral_zone.Quality, rows []editor_state_model.ZoneContentRow) {
	if neutral_zone.GetQualityFromIndex(quality.GetIndex()) == neutral_zone.QualityUnknown {
		return
	}

	copied := editor_state_model.CloneZoneContentRows(rows)
	this.UpdateState(func(settings *editor_state_model.EditorState) {
		*getNeutralContentRows(settings, quality) = copied
	})
}

// getNeutralContentRows returns the row list of settings that quality
// addresses, or nil when it names no tier.
func getNeutralContentRows(
	settings *editor_state_model.EditorState,
	quality neutral_zone.Quality) *[]editor_state_model.ZoneContentRow {
	switch quality {
	case neutral_zone.QualityLowest:
		return &settings.LowestNeutralContentRows
	case neutral_zone.QualityLow:
		return &settings.LowNeutralContentRows
	case neutral_zone.QualityMedium:
		return &settings.MediumNeutralContentRows
	case neutral_zone.QualityHigh:
		return &settings.HighNeutralContentRows
	case neutral_zone.QualityHighest:
		return &settings.HubZoneContentRows
	case neutral_zone.QualityUnknown:
		fallthrough
	default:
		return nil
	}
}
