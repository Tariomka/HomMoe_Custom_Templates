package generatorConfig_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
)

func TestWhenGameEndConditionsAreSet_ReturnsTheirCopy(t *testing.T) {
	t.Parallel()
	// Arrange
	expected := config.GameEndConditions{
		VictoryCondition: "win_condition_3",
		LostStartCity:    gofakeit.Bool(),
		LostStartCityDay: gofakeit.Number(1, 14),
		LostStartHero:    gofakeit.Bool(),
		CityHold:         gofakeit.Bool(),
		CityHoldDays:     gofakeit.Number(1, 28),
	}
	configured := expected
	configuration := config.NewGeneratorConfig()
	configuration.GameEndConditions = &configured

	// Act
	actual := configuration.GetGameEndConditions()

	// Assert
	assert.Equal(t, expected, actual)
}

func TestWhenGameEndConditionsAreNil_ReturnsStandardDefaults(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := config.NewGeneratorConfig()
	configuration.GameEndConditions = nil

	// Act
	actual := configuration.GetGameEndConditions()

	// Assert
	assert.Equal(t, config.GameEndConditions{
		VictoryCondition: "win_condition_1",
		LostStartCityDay: 3,
		CityHoldDays:     6,
	}, actual)
}
