package generatorConfig_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/config"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
)

func TestWhenQualityNamesATier_ReturnsRowsConfiguredForThatTier(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		subtestName string
		quality     neutral_zone.Quality
		expected    func(configuration *config.GeneratorConfig) []template_model.MandatoryContentItem
	}{
		{
			"WhenQualityIsLowest_ReturnsLowestNeutralRows",
			neutral_zone.QualityLowest,
			func(configuration *config.GeneratorConfig) []template_model.MandatoryContentItem {
				return configuration.LowestNeutralMandatoryContent
			},
		},
		{
			"WhenQualityIsLow_ReturnsLowNeutralRows",
			neutral_zone.QualityLow,
			func(configuration *config.GeneratorConfig) []template_model.MandatoryContentItem {
				return configuration.LowNeutralMandatoryContent
			},
		},
		{
			"WhenQualityIsMedium_ReturnsMediumNeutralRows",
			neutral_zone.QualityMedium,
			func(configuration *config.GeneratorConfig) []template_model.MandatoryContentItem {
				return configuration.MediumNeutralMandatoryContent
			},
		},
		{
			"WhenQualityIsHigh_ReturnsHighNeutralRows",
			neutral_zone.QualityHigh,
			func(configuration *config.GeneratorConfig) []template_model.MandatoryContentItem {
				return configuration.HighNeutralMandatoryContent
			},
		},
		{
			"WhenQualityIsHighest_ReturnsHubZoneRows",
			neutral_zone.QualityHighest,
			func(configuration *config.GeneratorConfig) []template_model.MandatoryContentItem {
				return configuration.HubZoneMandatoryContent
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.subtestName, func(t *testing.T) {
			t.Parallel()
			// Arrange
			configuration := newConfigurationWithRowsForEveryTier()

			// Act
			actual := configuration.GetNeutralMandatoryContent(testCase.quality)

			// Assert
			assert.Equal(t, testCase.expected(configuration), actual)
		})
	}
}

func TestWhenQualityIsUnknown_ReturnsNil(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := newConfigurationWithRowsForEveryTier()

	// Act
	actual := configuration.GetNeutralMandatoryContent(neutral_zone.QualityUnknown)

	// Assert
	assert.Nil(t, actual)
}

func TestWhenQualityIsOutOfRange_ReturnsNil(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := newConfigurationWithRowsForEveryTier()
	outOfRange := neutral_zone.QualityHighest + neutral_zone.Quality(gofakeit.Number(1, 100))

	// Act
	actual := configuration.GetNeutralMandatoryContent(outOfRange)

	// Assert
	assert.Nil(t, actual)
}

func TestWhenTierRowsAreNil_ReturnsNil(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := newConfigurationWithRowsForEveryTier()
	configuration.MediumNeutralMandatoryContent = nil

	// Act
	actual := configuration.GetNeutralMandatoryContent(neutral_zone.QualityMedium)

	// Assert
	assert.Nil(t, actual)
}

func TestWhenTierRowsAreEmpty_ReturnsEmptyRowsRatherThanNil(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := newConfigurationWithRowsForEveryTier()
	configuration.MediumNeutralMandatoryContent = []template_model.MandatoryContentItem{}

	// Act
	actual := configuration.GetNeutralMandatoryContent(neutral_zone.QualityMedium)

	// Assert
	assert.Equal(t, []template_model.MandatoryContentItem{}, actual)
}

// The lookup lends the configured rows instead of copying them; callers clone
// before they change anything.
func TestWhenRowsAreReturned_SharesStorageWithTheConfiguration(t *testing.T) {
	t.Parallel()
	// Arrange
	configuration := newConfigurationWithRowsForEveryTier()

	// Act
	actual := configuration.GetNeutralMandatoryContent(neutral_zone.QualityHigh)

	// Assert
	assert.Same(t, &configuration.HighNeutralMandatoryContent[0], &actual[0])
}

// newConfigurationWithRowsForEveryTier populates all six row lists, the player
// one included, so a lookup that picks the wrong list cannot pass by accident.
func newConfigurationWithRowsForEveryTier() *config.GeneratorConfig {
	configuration := config.NewGeneratorConfig()
	configuration.PlayerZoneMandatoryContent = newTierRows("player")
	configuration.LowestNeutralMandatoryContent = newTierRows("lowest")
	configuration.LowNeutralMandatoryContent = newTierRows("low")
	configuration.MediumNeutralMandatoryContent = newTierRows("medium")
	configuration.HighNeutralMandatoryContent = newTierRows("high")
	configuration.HubZoneMandatoryContent = newTierRows("hub")
	return configuration
}

// newTierRows builds fuzzed rows whose SIDs carry the tier name, so the rows of
// two tiers can never be equal.
func newTierRows(tier string) []template_model.MandatoryContentItem {
	return []template_model.MandatoryContentItem{
		{SID: tier + "_" + gofakeit.LetterN(8), GuardValue: gofakeit.Number(1, 100000)},
		{SID: tier + "_" + gofakeit.LetterN(8), IsGuarded: gofakeit.Bool()},
	}
}
