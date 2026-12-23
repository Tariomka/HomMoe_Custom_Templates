package assetProvider_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/helpers/data"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/preview"
	"github.com/stretchr/testify/assert"
)

func TestWhenPlayerZoneIsDrawn_CanvasIsMutated(t *testing.T) {
	t.Parallel()
	// Arrange
	blankPixels := append([]uint8(nil), newCanvas().Pix...)

	// Act
	canvas := renderPlayer(t, preview.Zone{Owner: 1, Type: preview.ZoneTypePlayer})

	// Assert
	assert.NotEqual(t, blankPixels, canvas.Pix)
}

func TestWhenOwnerIsBelowRange_FallsBackToFirstPlayerSprite(t *testing.T) {
	t.Parallel()
	// Arrange
	firstPlayerCanvas := renderPlayer(t, preview.Zone{Owner: 1, Type: preview.ZoneTypePlayer})

	// Act
	canvas := renderPlayer(t, preview.Zone{Owner: 0, Type: preview.ZoneTypePlayer})

	// Assert
	assert.Equal(t, firstPlayerCanvas.Pix, canvas.Pix)
}

func TestWhenOwnerIsAboveRange_FallsBackToLastPlayerSprite(t *testing.T) {
	t.Parallel()
	// Arrange
	lastPlayerCanvas := renderPlayer(t, preview.Zone{Owner: 8, Type: preview.ZoneTypePlayer})

	// Act
	canvas := renderPlayer(t, preview.Zone{Owner: 99, Type: preview.ZoneTypePlayer})

	// Assert
	assert.Equal(t, lastPlayerCanvas.Pix, canvas.Pix)
}

func TestWhenOwnersDiffer_DrawsDifferentSprites(t *testing.T) {
	t.Parallel()
	// Arrange
	firstPlayerCanvas := renderPlayer(t, preview.Zone{Owner: 1, Type: preview.ZoneTypePlayer})

	// Act
	canvas := renderPlayer(t, preview.Zone{Owner: 2, Type: preview.ZoneTypePlayer})

	// Assert
	assert.NotEqual(t, firstPlayerCanvas.Pix, canvas.Pix)
}

// The recorded hashes pin every pixel of a stamped sprite: where its destination
// rectangle starts, how each pixel maps back into the sprite and how the four
// neighbouring texels are weighted.
func TestWhenAPlayerZoneIsStamped_KeepsItsRecordedCanvas(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name       string
		center     data.Vec2[float64]
		scale      float64
		canvasHash string
	}{
		{name: "FractionalCenter", center: data.NewVec2(31.37, 33.81), scale: spriteScale,
			canvasHash: "3f58243b1979bbb341279366de0f0ce0aca7eb679ad626a40d52c9b03d505589"},
		{name: "CenterLeftOfTheCanvas", center: data.NewVec2(-3.25, 20.5), scale: spriteScale,
			canvasHash: "082160c978c68d9bdb45b08f4e96c7a505b7dd5aa00702076aaf09386bd87ebe"},
		{name: "EnlargedSprite", center: data.NewVec2(30.6, 35.2), scale: 1.15,
			canvasHash: "dfc0d4acdd238240f0d3b79ed24df347aaece4f9f1fa49a9a50d9d71b0f015b2"},
		// The leftmost destination pixel samples the sprite at -0.25.
		{name: "NegativeSamplePosition", center: data.NewVec2(48.25, 48.25), scale: 1,
			canvasHash: "e5fd6dd2635502010efee5b88ce0329e954fc5637125533a5ab4752406354024"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name+"_KeepsItsRecordedCanvas", func(t *testing.T) {
			t.Parallel()
			// Arrange
			canvas := newCanvas()
			provider := mustNewProvider(t)

			// Act
			provider.DrawPlayerZone(canvas, preview.Zone{Owner: 3}, testCase.center, testCase.scale)

			// Assert
			assert.Equal(t, testCase.canvasHash, canvasHash(canvas))
		})
	}
}
