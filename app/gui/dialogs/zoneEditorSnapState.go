package dialogs

import (
	"gioui.org/widget"
	"github.com/Tariomka/hommoe_custom_templates/internal/models"
)

type zoneEditorSnapState struct {
	snapBool widget.Bool
	lastSnap models.ZoneEditorSnapResult
}
