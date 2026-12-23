package performance_test

import (
	"image"
	"math"
	"strconv"
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/preview"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/preview_service"
	"github.com/Tariomka/hommoe_custom_templates/test/test_helpers"
	"github.com/stretchr/testify/require"
)

const (
	rasterZoneRadius  = 21.0
	rasterAnchorZone  = "Anchor"
	rasterCanvasSide  = 700.0
	rasterEdgeSpread  = 300.0
	rasterAnchorPoint = rasterCanvasSide / 2

	// rasterInteriorSpread keeps the zone ring clear of the border, which leaves the
	// asset fitter at the identity; rasterBorderSpread pushes it against the border,
	// so the fitter pulls every zone and every connector point back inside.
	rasterInteriorSpread = 180.0
	rasterBorderSpread   = 330.0
)

// BenchmarkPreviewGeneratorService_CreatePreviewImage measures one full preview
// raster, which the preview panel and the exported PNG both pay for. The layout is
// fixed. The connector cases hold no zones, so the strokes are not hidden behind
// per-zone artwork costs, and their edge counts are large enough that a per-edge
// full-image buffer would show up in the reported allocations. The zone cases stamp
// artwork at fractional centers and several scales, with and without the fitter.
func BenchmarkPreviewGeneratorService_CreatePreviewImage(b *testing.B) {
	benchmarkCases := []struct {
		name           string
		edgeCount      int
		connectionType preview.ConnectionType
		hasRoad        bool
		stacked        bool
		zoneCount      int
		zoneSpread     float64
		zoneRadius     float64
	}{
		{name: "NoConnections", edgeCount: 0},
		{name: "DirectRoaded_1", edgeCount: 1, connectionType: preview.ConnectionTypeDirect, hasRoad: true},
		{name: "DirectRoadless_1", edgeCount: 1, connectionType: preview.ConnectionTypeDirect},
		{name: "DirectRoaded_32", edgeCount: 32, connectionType: preview.ConnectionTypeDirect, hasRoad: true},
		{name: "DirectRoadless_32", edgeCount: 32, connectionType: preview.ConnectionTypeDirect},
		{name: "DirectRoaded_128", edgeCount: 128, connectionType: preview.ConnectionTypeDirect, hasRoad: true},
		{name: "DirectRoadless_128", edgeCount: 128, connectionType: preview.ConnectionTypeDirect},
		{name: "PortalRoaded_32", edgeCount: 32, connectionType: preview.ConnectionTypePortal, hasRoad: true},
		{name: "PortalRoadless_32", edgeCount: 32, connectionType: preview.ConnectionTypePortal},
		{name: "PortalRoadless_128", edgeCount: 128, connectionType: preview.ConnectionTypePortal},
		{name: "DirectRoadedStacked_128", edgeCount: 128,
			connectionType: preview.ConnectionTypeDirect, hasRoad: true, stacked: true},
		{name: "DirectRoadlessStacked_128", edgeCount: 128,
			connectionType: preview.ConnectionTypeDirect, stacked: true},
		{name: "ArenaRoaded_32", edgeCount: 32, connectionType: preview.ConnectionTypeGladiatorArena, hasRoad: true},
		{name: "ZonesInterior_24", zoneCount: 24, zoneSpread: rasterInteriorSpread, zoneRadius: rasterZoneRadius},
		{name: "ZonesFitted_24", zoneCount: 24, zoneSpread: rasterBorderSpread, zoneRadius: rasterZoneRadius},
		{name: "ZonesFittedShrunk_24", zoneCount: 24, zoneSpread: rasterBorderSpread, zoneRadius: 15.5},
		{name: "ZonesFittedEnlarged_24", zoneCount: 24, zoneSpread: rasterBorderSpread, zoneRadius: 30},
		{name: "ZonesFittedDirectRoaded_24_32", edgeCount: 32, connectionType: preview.ConnectionTypeDirect,
			hasRoad: true, zoneCount: 24, zoneSpread: rasterBorderSpread, zoneRadius: rasterZoneRadius},
	}

	for _, benchmarkCase := range benchmarkCases {
		b.Run(benchmarkCase.name, func(b *testing.B) {
			zoneRadius := benchmarkCase.zoneRadius
			if zoneRadius == 0 {
				zoneRadius = rasterZoneRadius
			}
			fixture := test_helpers.PreviewRasterFixture{Layout: preview.Layout{
				Positions: map[string]data.Vec2[float64]{
					rasterAnchorZone: data.NewVec2(rasterAnchorPoint, rasterAnchorPoint)},
				Zones: newRasterZones(benchmarkCase.zoneCount, benchmarkCase.zoneSpread),
				Connections: newRasterConnections(benchmarkCase.edgeCount,
					benchmarkCase.connectionType, benchmarkCase.hasRoad, benchmarkCase.stacked),
				ZoneRadius: zoneRadius,
			}}
			generator, err := preview_service.NewPreviewGenerator(fixture)
			require.NoError(b, err)

			var canvas *image.RGBA

			b.ReportAllocs()
			for b.Loop() {
				canvas = generator.CreatePreviewImage(nil, config.TopologyRandom)
			}

			require.NotNil(b, canvas)
		})
	}
}

// newRasterZones rings the canvas center with zones whose centers are fractional, a
// third of them player zones, so both sprite families are stamped and resampled.
func newRasterZones(zoneCount int, spread float64) []preview.Zone {
	center := data.NewVec2(rasterAnchorPoint, rasterAnchorPoint)
	zones := make([]preview.Zone, 0, zoneCount)
	for index := range zoneCount {
		angle := 0.37 + 2*math.Pi*float64(index)/float64(zoneCount)
		zone := preview.Zone{
			Name:    "Zone" + strconv.Itoa(index),
			Center:  center.Add(data.NewVec2(spread*math.Cos(angle), spread*math.Sin(angle))),
			Type:    preview.ZoneTypeNeutral,
			Quality: neutral_zone.GetQualityFromIndex(index % 5),
			Castles: index % 2,
		}
		if index%3 == 0 {
			zone.Type, zone.Owner = preview.ZoneTypePlayer, 1+index%8
		}
		zones = append(zones, zone)
	}

	return zones
}

// newRasterConnections lays the edges out as chords through the canvas center, either
// fanned around it or stacked on one geometry. Stacking is the worst case for a
// per-edge composite, because every edge covers the same pixels.
func newRasterConnections(
	edgeCount int, connectionType preview.ConnectionType, hasRoad, stacked bool) []preview.Connection {
	center := data.NewVec2(rasterAnchorPoint, rasterAnchorPoint)
	connections := make([]preview.Connection, 0, edgeCount)
	for index := range edgeCount {
		angle := math.Pi * float64(index) / math.Max(float64(edgeCount), 1)
		if stacked {
			angle = 0
		}

		offset := data.NewVec2(rasterEdgeSpread*math.Cos(angle), rasterEdgeSpread*math.Sin(angle))
		connections = append(connections, preview.Connection{
			Start:   center.Add(offset),
			Ctrl:    center,
			End:     center.Subtract(offset),
			Type:    connectionType,
			HasRoad: hasRoad,
		})
	}

	return connections
}
