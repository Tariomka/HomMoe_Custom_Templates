package generatorConfig_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/stretchr/testify/assert"
)

func TestWhenGameModeIsSingleHero_ReturnsTrue(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := config.NewGeneratorConfig()
	configuration.GameMode = "SingleHero"

	// Act
	actual := configuration.IsSingleHeroMode()

	// Assert
	assert.True(t, actual)
}

func TestWhenGameModeIsClassic_ReturnsFalse(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := config.NewGeneratorConfig()
	configuration.GameMode = "Classic"

	// Act
	actual := configuration.IsSingleHeroMode()

	// Assert
	assert.False(t, actual)
}
