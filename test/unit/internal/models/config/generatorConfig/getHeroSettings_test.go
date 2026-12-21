package generatorConfig_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
)

func TestWhenSingleHeroModeIsActive_ReturnsExactlyOneHero(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := config.NewGeneratorConfig()
	configuration.GameMode = "SingleHero"
	configuration.HeroSettings = newFuzzedHeroSettings()

	// Act
	actual := configuration.GetHeroSettings()

	// Assert
	assert.Equal(t, config.HeroSettings{HeroCountMin: 1, HeroCountMax: 1, HeroCountIncrement: 1}, actual)
}

func TestWhenSingleHeroModeIsInactive_ReturnsConfiguredHeroSettings(t *testing.T) {
	t.Parallel()
	// Arrange
	expected := newFuzzedHeroSettings()
	configuration := config.NewGeneratorConfig()
	configuration.GameMode = "Classic"
	configuration.HeroSettings = expected

	// Act
	actual := configuration.GetHeroSettings()

	// Assert
	assert.Equal(t, expected, actual)
}

// newFuzzedHeroSettings never yields the single-hero triple, so the two modes
// cannot be mistaken for one another.
func newFuzzedHeroSettings() config.HeroSettings {
	return config.HeroSettings{
		HeroCountMin:       gofakeit.Number(2, 6),
		HeroCountMax:       gofakeit.Number(7, 12),
		HeroCountIncrement: gofakeit.Number(2, 4),
	}
}
