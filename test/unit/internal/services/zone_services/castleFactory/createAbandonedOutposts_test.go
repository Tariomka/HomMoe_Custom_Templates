package castleFactory_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
)

func TestWhenOutpostCountIsZero_CreatesNoOutposts(t *testing.T) {
	t.Parallel()
	// Arrange
	factory := zone_services.NewCastleFactory()

	// Act
	outposts := factory.CreateAbandonedOutposts(newOutpostProfile(), newUnitTuning(), 0)

	// Assert
	assert.Nil(t, outposts)
}

func TestWhenOutpostCountIsAboveOne_CreatesThatManyOutposts(t *testing.T) {
	t.Parallel()
	// Arrange
	factory := zone_services.NewCastleFactory()
	count := gofakeit.Number(2, 6)

	// Act
	outposts := factory.CreateAbandonedOutposts(newOutpostProfile(), newUnitTuning(), count)

	// Assert
	assert.Len(t, outposts, count)
}

func TestWhenOutpostIsCreated_BuildsGuardedOutpostFromTheExtraCityProfileValues(t *testing.T) {
	t.Parallel()
	// Arrange
	factory := zone_services.NewCastleFactory()

	// Act
	outposts := factory.CreateAbandonedOutposts(newOutpostProfile(), newUnitTuning(), 1)

	// Assert
	assert.Equal(t, []template_model.MainObject{{
		Type:                     "AbandonedOutpost",
		GuardChance:              1,
		GuardValue:               4000,
		GuardWeeklyIncrement:     0.10,
		BuildingsConstructionSid: "extra_buildings_sid",
		Faction:                  &template_model.TypedRef{Type: "FromList"},
		Placement:                "Uniform",
		PlacementArgs:            []string{"false", "-0.8", "3"},
	}}, outposts)
}

func TestWhenBorderGuardStrengthIsRaised_ScalesTheOutpostGuardValue(t *testing.T) {
	t.Parallel()
	// Arrange
	factory := zone_services.NewCastleFactory()
	tuning := newUnitTuning()
	tuning.BorderGuardStrengthMultiplier = 1.5

	// Act
	outposts := factory.CreateAbandonedOutposts(newOutpostProfile(), tuning, 1)

	// Assert
	assert.Equal(t, 6000, outposts[0].GuardValue)
}

// newOutpostProfile keeps the primary and the extra city values apart, so an
// outpost built from the wrong pair is told apart.
func newOutpostProfile() neutral_zone.Profile {
	return neutral_zone.Profile{
		PrimaryCityGuardValue: 9000,
		ExtraCityGuardValue:   4000,
		PrimaryBuildingsSid:   "primary_buildings_sid",
		ExtraBuildingsSid:     "extra_buildings_sid",
	}
}
