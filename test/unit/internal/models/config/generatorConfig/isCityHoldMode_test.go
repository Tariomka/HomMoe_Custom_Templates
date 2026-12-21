package generatorConfig_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/stretchr/testify/assert"
)

func TestWhenCityHoldFlagAndVictoryConditionVary_ReportsCityHoldModeAccordingly(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		subtestName string
		mutate      func(configuration *config.GeneratorConfig)
		expected    bool
	}{
		{
			"WhenCityHoldFlagIsSet_ReturnsTrue",
			func(configuration *config.GeneratorConfig) {
				configuration.GameEndConditions.CityHold = true
			},
			true,
		},
		{
			"WhenVictoryConditionIsCityHold_ReturnsTrue",
			func(configuration *config.GeneratorConfig) {
				configuration.GameEndConditions.VictoryCondition = "win_condition_5"
			},
			true,
		},
		{
			"WhenFlagIsClearAndVictoryConditionIsStandard_ReturnsFalse",
			func(_ *config.GeneratorConfig) {},
			false,
		},
		{
			"WhenGameEndConditionsAreNil_ReturnsFalse",
			func(configuration *config.GeneratorConfig) {
				configuration.GameEndConditions = nil
			},
			false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.subtestName, func(t *testing.T) {
			t.Parallel()
			// Arrange
			configuration := config.NewGeneratorConfig()
			testCase.mutate(configuration)

			// Act
			actual := configuration.IsCityHoldMode()

			// Assert
			assert.Equal(t, testCase.expected, actual)
		})
	}
}
