package connection_editor

import (
	"math"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers"
	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/internal/models"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/preview"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/connection_editor/connection_editor_interfaces"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/preview_service"
)

const (
	edgeHitReachPx     = 9.0 // how close a point must be to a curve to hit it.
	edgeHitSampleCount = 21  // how many points along a curve are distance-tested.
)

// Snapping tunables - adjust the feel of the snap toggle here.
const (
	// gridCellsPerZoneDiameter sets the snap-grid density: the distance
	// between adjacent grid lines is (zone diameter) / gridCellsPerZoneDiameter.
	gridCellsPerZoneDiameter = 7.0
	// gridSnapThresholdPx is the "light" hold distance (canvas px) within
	// which a dragged zone's edges/center stick to a grid line.
	gridSnapThresholdPx = 4.0
	// zoneSnapThresholdPx is the "heavier" hold distance (canvas px) within
	// which a dragged zone's edges/center stick to the horizontal or vertical
	// extension of another zone's edge or center.
	zoneSnapThresholdPx = 9.0
)

// ZoneEditorGeometryService computes the manual zone editor's canvas geometry.
// Node placement is delegated to the preview layout service, so the editor and
// the preview tab always agree on where a zone sits.
type ZoneEditorGeometryService struct {
	previewLayout preview_service.IPreviewLayoutService
}

func NewZoneEditorGeometryService(
	previewLayout preview_service.IPreviewLayoutService) connection_editor_interfaces.IZoneEditorGeometryService {
	return &ZoneEditorGeometryService{previewLayout: previewLayout}
}

func (this *ZoneEditorGeometryService) BuildGeometry(
	zones []template_model.Zone,
	connections []template_model.Connection,
	topology config.MapTopology,
	canvasSide int) models.ZoneEditorGeometry {
	template := &template_model.Template{
		Variants: []template_model.Variant{{
			Zones:       zones,
			Connections: connections,
		}},
	}
	layout := this.previewLayout.BuildPreviewLayout(template, topology, float64(canvasSide))
	return models.ZoneEditorGeometry{
		Positions:  layout.Positions,
		Zones:      layout.Zones,
		ZoneRadius: layout.ZoneRadius,
		Edges:      buildEdges(connections, layout.Positions, layout.ZoneRadius),
	}
}

func (this *ZoneEditorGeometryService) HitTestNode(
	position models.Position,
	positions map[string]models.Position,
	zoneRadius float64) string {
	best := ""
	bestDistance := math.MaxFloat64
	for name, center := range positions {
		distance := position.Subtract(center).Distance()
		if distance <= zoneRadius && distance < bestDistance {
			bestDistance = distance
			best = name
		}
	}
	return best
}

func (this *ZoneEditorGeometryService) HitTestEdge(position models.Position, edges []models.ZoneEditorEdge) int {
	best := -1
	bestDistance := edgeHitReachPx
	for index := range edges {
		edge := edges[index]
		for step := range edgeHitSampleCount {
			ratio := float64(step) / float64(edgeHitSampleCount-1)
			bezierPoint := helpers.GetVectorOnQuadraticBezierCurve(
				edge.StartPoint,
				edge.ControlPoint,
				edge.EndPoint,
				ratio)
			distance := position.Subtract(bezierPoint).Distance()
			if distance < bestDistance {
				bestDistance = distance
				best = index
			}
		}
	}
	return best
}

func (this *ZoneEditorGeometryService) GridStep(zoneRadius float64) float64 {
	return zoneRadius * 2.0 / gridCellsPerZoneDiameter
}

func (this *ZoneEditorGeometryService) SnapPosition(
	position models.Position,
	positions map[string]models.Position,
	zoneRadius float64,
	draggedZone string) models.ZoneEditorSnapResult {
	if zoneRadius <= 0 {
		return models.ZoneEditorSnapResult{Position: position}
	}

	snapPoints := zoneSnapPoints(position, zoneRadius)
	guideMove, guide := nearestZoneGuide(snapPoints, positions, draggedZone, zoneRadius)
	gridMove := nearestGridLine(snapPoints, this.GridStep(zoneRadius))

	result := models.ZoneEditorSnapResult{}
	result.Position.X, result.Guide.X, result.HasGuideX = resolveAxis(position.X, guideMove.X, guide.X, gridMove.X)
	result.Position.Y, result.Guide.Y, result.HasGuideY = resolveAxis(position.Y, guideMove.Y, guide.Y, gridMove.Y)
	return result
}

// buildEdges lays every connection whose two endpoints have a position out along
// the curve the preview draws it with, adding the label point the editor needs.
func buildEdges(
	connections []template_model.Connection,
	positions map[string]models.Position,
	zoneRadius float64) []models.ZoneEditorEdge {
	curves := preview.ConnectionCurveLayout{Positions: positions, ZoneRadius: zoneRadius}.Build(connections)
	edges := make([]models.ZoneEditorEdge, 0, len(curves))
	for _, curve := range curves {
		edges = append(edges, models.ZoneEditorEdge{
			ConnectionIndex: curve.ConnectionIndex,
			StartPoint:      curve.Start,
			EndPoint:        curve.End,
			ControlPoint:    curve.Control,
			MidPoint:        helpers.GetVectorOnQuadraticBezierCurve(curve.Start, curve.Control, curve.End, 0.5),
		})
	}
	return edges
}

// zoneSnapPoints returns the three points a zone aligns by: its center and the
// two opposite corners of its bounding square, lowest coordinates first. On each
// axis their components are the zone's leading edge, center and trailing edge.
func zoneSnapPoints(center models.Position, radius float64) [3]models.Position {
	reach := data.NewVec2(radius, radius)
	return [3]models.Position{center.Subtract(reach), center, center.Add(reach)}
}

// nearestZoneGuide finds, per axis, the smallest move that puts a snap point of
// the dragged zone on a snap point of another zone, and the line it lands on.
func nearestZoneGuide(
	snapPoints [3]models.Position,
	positions map[string]models.Position,
	draggedZone string,
	radius float64) (move, guide models.Position) {
	move = data.NewVec2(math.MaxFloat64, math.MaxFloat64)
	for name, center := range positions {
		if name == draggedZone {
			continue
		}

		for _, candidate := range zoneSnapPoints(center, radius) {
			for _, point := range snapPoints {
				delta := candidate.Subtract(point)
				if isNearerGuide(delta.X, candidate.X, move.X, guide.X) {
					move.X, guide.X = delta.X, candidate.X
				}
				if isNearerGuide(delta.Y, candidate.Y, move.Y, guide.Y) {
					move.Y, guide.Y = delta.Y, candidate.Y
				}
			}
		}
	}
	return move, guide
}

// isNearerGuide reports whether a move onto a guide beats the best one so far:
// the smaller move wins, and of two equal moves the lower guide, which keeps
// the outcome independent of the order the zones are visited in.
func isNearerGuide(move, guide, bestMove, bestGuide float64) bool {
	distance, bestDistance := math.Abs(move), math.Abs(bestMove)
	return distance < bestDistance || (distance == bestDistance && guide < bestGuide)
}

// nearestGridLine finds, per axis, the smallest move that puts a snap point of
// the dragged zone on a grid line.
func nearestGridLine(snapPoints [3]models.Position, step float64) models.Position {
	nearest := data.NewVec2(math.MaxFloat64, math.MaxFloat64)
	for _, point := range snapPoints {
		move := point.DivideScalar(step).Round().MultiplyScalar(step).Subtract(point)
		if math.Abs(move.X) < math.Abs(nearest.X) {
			nearest.X = move.X
		}
		if math.Abs(move.Y) < math.Abs(nearest.Y) {
			nearest.Y = move.Y
		}
	}
	return nearest
}

// resolveAxis settles one axis: a zone guide within reach wins over the grid,
// and with neither in reach the value stays where it is.
func resolveAxis(value, guideMove, guide, gridMove float64) (snapped, heldGuide float64, holdsGuide bool) {
	if math.Abs(guideMove) <= zoneSnapThresholdPx {
		return value + guideMove, guide, true
	}
	if math.Abs(gridMove) <= gridSnapThresholdPx {
		return value + gridMove, 0, false
	}
	return value, 0, false
}
