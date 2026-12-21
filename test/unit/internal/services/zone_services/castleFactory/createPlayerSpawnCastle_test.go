package castleFactory_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model"
	"github.com/Tariomka/hommoe_custom_templates/internal/services/zone_services"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
)

func TestWhenPlayerAndGuardValueAreGiven_CreatesUniformlyPlacedSpawnCastleForThatPlayer(t *testing.T) {
	t.Parallel()
	// Arrange
	factory := zone_services.NewCastleFactory()
	playerName := "Player" + gofakeit.DigitN(1)
	guardValue := gofakeit.Number(1000, 50000)

	// Act
	castle := factory.CreatePlayerSpawnCastle(playerName, guardValue)

	// Assert
	assert.Equal(t, template_model.MainObject{
		Type:                     "Spawn",
		Spawn:                    playerName,
		RemoveGuardIfHasOwner:    true,
		GuardChance:              1,
		GuardValue:               guardValue,
		GuardWeeklyIncrement:     0.10,
		BuildingsConstructionSid: "default_buildings_construction",
		Placement:                "Uniform",
		PlacementArgs:            []string{"true", "0.7", "0"},
	}, castle)
}
