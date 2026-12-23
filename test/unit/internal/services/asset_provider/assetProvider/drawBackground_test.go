package assetProvider_test

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWhenBackgroundIsDrawn_CanvasIsMutated(t *testing.T) {
	t.Parallel()
	// Arrange
	provider := mustNewProvider(t)
	canvas := newCanvas()
	blankPixels := append([]uint8(nil), canvas.Pix...)

	// Act
	provider.DrawBackground(canvas)

	// Assert
	assert.NotEqual(t, blankPixels, canvas.Pix)
}

func TestWhenBackgroundIsDrawn_EveryPixelIsOpaque(t *testing.T) {
	t.Parallel()
	// Arrange
	provider := mustNewProvider(t)
	canvas := newCanvas()

	// Act
	provider.DrawBackground(canvas)

	// Assert
	minAlpha := uint8(255)
	for offset := 3; offset < len(canvas.Pix); offset += 4 {
		minAlpha = min(minAlpha, canvas.Pix[offset])
	}
	assert.Equal(t, uint8(255), minAlpha)
}

// The background is resampled to the canvas size, so the recorded hash pins the
// size ratio and the bilinear sample of every pixel.
func TestWhenBackgroundIsDrawn_KeepsItsRecordedCanvas(t *testing.T) {
	t.Parallel()
	// Arrange
	provider := mustNewProvider(t)
	canvas := image.NewRGBA(image.Rect(0, 0, 61, 47))

	// Act
	provider.DrawBackground(canvas)

	// Assert
	assert.Equal(t, "415cc89c03ce538c632f5af22f4e2967367f3b86341f111575831f93df3fcd99", canvasHash(canvas))
}

// The canvas starts one pixel left of the origin, so its first column samples the
// background at a negative position, where truncating toward zero and rounding down pick
// different texels.
func TestWhenTheCanvasStartsLeftOfTheOrigin_KeepsItsRecordedCanvas(t *testing.T) {
	t.Parallel()
	// Arrange
	provider := mustNewProvider(t)
	canvas := image.NewRGBA(image.Rect(-1, 0, 2799, 1))

	// Act
	provider.DrawBackground(canvas)

	// Assert
	assert.Equal(t, "9d1379cdece79b8b80a95da7e749d4016b5f7bbb3e30b1f62ade3bcca58e8f6a", canvasHash(canvas))
}
