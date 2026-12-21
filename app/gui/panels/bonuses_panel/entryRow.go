package bonuses_panel

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/constants"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/themes"
	"github.com/Tariomka/hommoe_custom_templates/app/gui/widgets"
)

// getEntryRowWidget renders one read-only list row: category dot, primary label, dim
// trailing label, and a remove button.
func getEntryRowWidget(
	theme *material.Theme,
	dotColor color.NRGBA,
	name, trailing string,
	removeBtn *widget.Clickable) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(2), Bottom: unit.Dp(2)}.Layout(gtx,
			func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						size := gtx.Dp(constants.DefaultRoundnessLarge)
						paint.FillShape(gtx.Ops, dotColor, clip.Ellipse{Max: image.Pt(size, size)}.Op(gtx.Ops))
						return layout.Dimensions{Size: image.Pt(size, size)}
					}),
					widgets.NewDefaultComponentSpacer(),
					layout.Rigid(widgets.NewLabelBigWidget(theme, name, themes.ColorsBase.Text)),
					widgets.NewDefaultComponentSpacer(),
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						if trailing == "" {
							return layout.Dimensions{}
						}

						return widgets.NewDimmedLabelWidget(theme, trailing)(gtx)
					}),
					layout.Rigid(widgets.NewButtonWidget(theme, "X", removeBtn, false)),
				)
			},
		)
	}
}

// clickedIndex returns the index of the first clicked button, or -1.
func clickedIndex(gtx layout.Context, buttons []widget.Clickable) int {
	for i := range buttons {
		if buttons[i].Clicked(gtx) {
			return i
		}
	}

	return -1
}

// resizeClickables grows or shrinks a clickable pool to the wanted length.
func resizeClickables(buttons []widget.Clickable, length int) []widget.Clickable {
	for len(buttons) < length {
		buttons = append(buttons, widget.Clickable{})
	}
	return buttons[:length]
}
