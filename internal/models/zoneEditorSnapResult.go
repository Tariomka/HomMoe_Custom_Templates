package models

// ZoneEditorSnapResult is the outcome of snapping a dragged zone's center.
// Guide carries the alignment lines the zone is holding onto: Guide.X is a
// vertical line, Guide.Y a horizontal one. A component is only meaningful when
// the matching HasGuide flag is set, and is zero otherwise.
type ZoneEditorSnapResult struct {
	Position  Position
	Guide     Position
	HasGuideX bool
	HasGuideY bool
}
