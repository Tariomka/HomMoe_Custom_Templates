package generatorConfig_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/stretchr/testify/assert"
)

func TestWhenTournamentRulesAndVictoryConditionVary_ReportsTournamentModeAccordingly(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		subtestName string
		mutate      func(configuration *config.GeneratorConfig)
		expected    bool
	}{
		{
			"WhenTournamentRulesAreEnabled_ReturnsTrue",
			func(configuration *config.GeneratorConfig) {
				configuration.TournamentRules.Enabled = true
			},
			true,
		},
		{
			"WhenVictoryConditionIsTournament_ReturnsTrue",
			func(configuration *config.GeneratorConfig) {
				configuration.GameEndConditions.VictoryCondition = "win_condition_6"
			},
			true,
		},
		{
			"WhenVictoryConditionIsTournamentWithoutTournamentRules_ReturnsTrue",
			func(configuration *config.GeneratorConfig) {
				configuration.TournamentRules = nil
				configuration.GameEndConditions.VictoryCondition = "win_condition_6"
			},
			true,
		},
		{
			"WhenTournamentRulesAreEnabledWithoutGameEndConditions_ReturnsTrue",
			func(configuration *config.GeneratorConfig) {
				configuration.TournamentRules.Enabled = true
				configuration.GameEndConditions = nil
			},
			true,
		},
		{
			"WhenRulesAreDisabledAndVictoryConditionIsStandard_ReturnsFalse",
			func(_ *config.GeneratorConfig) {},
			false,
		},
		{
			"WhenTournamentRulesAndGameEndConditionsAreNil_ReturnsFalse",
			func(configuration *config.GeneratorConfig) {
				configuration.TournamentRules = nil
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
			actual := configuration.IsTournamentMode()

			// Assert
			assert.Equal(t, testCase.expected, actual)
		})
	}
}
