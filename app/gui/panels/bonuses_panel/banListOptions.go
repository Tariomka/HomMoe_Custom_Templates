package bonuses_panel

import (
	"image/color"

	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/dialogs"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/interfaces"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/themes"
)

// banListOptions is what tells one ban list from another: its labels, the
// picker its add button opens over the SIDs already listed, and how a listed
// SID is shown.
type banListOptions struct {
	title      string
	addLabel   string
	emptyLabel string
	openPicker func(excluded []string, onPicked func(ids []string)) interfaces.IDialog
	describe   func(sid string) (name, trailing string, dotColor color.NRGBA)
}

func newBannedItemsOptions() banListOptions {
	return banListOptions{
		title:      "Banned items",
		addLabel:   "+ Add banned item...",
		emptyLabel: "(no banned items)",
		openPicker: func(excluded []string, onPicked func(ids []string)) interfaces.IDialog {
			return dialogs.NewItemPickerDialog("Ban Items", excluded, onPicked)
		},
		describe: func(sid string) (string, string, color.NRGBA) {
			name, category := constants.GetBannedItemLabel(sid)
			return name, category, banCategoryColor(category)
		},
	}
}

func newBannedSpellsOptions() banListOptions {
	return banListOptions{
		title:      "Banned spells",
		addLabel:   "+ Add banned spell...",
		emptyLabel: "(no banned spells)",
		openPicker: func(excluded []string, onPicked func(ids []string)) interfaces.IDialog {
			return dialogs.NewSpellPickerDialog(excluded, false, func(ids []string, _ bool) { onPicked(ids) })
		},
		describe: func(sid string) (string, string, color.NRGBA) {
			name, school := constants.GetSpellNameAndSchool(sid)
			return name, school, constants.GetSpellSchoolColorFromDisplayName(school)
		},
	}
}

func banCategoryColor(category string) color.NRGBA {
	switch category {
	case "Movement":
		return themes.ColorsDotCategories.Movement
	case "Diplomacy":
		return themes.ColorsDotCategories.Resource
	case "Combat":
		return themes.ColorsDotCategories.Combat
	case "Magic", "Spell":
		return themes.ColorsDotCategories.Magic
	case "Set":
		return themes.ColorsDotCategories.Set
	}
	return themes.ColorsDotCategories.Default
}
