package uniformPlacementAnchor_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/entities/template_entity"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model/template_variant_model"
	"github.com/stretchr/testify/assert"
)

func TestWhenAnchorsAreFlattened_EveryAnchorIsCarriedAcross(t *testing.T) {
	t.Parallel()
	// Arrange
	models := []template_variant_model.UniformPlacementAnchor{
		{Type: "Zone", Weight: 1, ZoneName: "Spawn-B"},
		{Type: "Zone", Weight: 2, ZoneName: "Side-D"},
	}

	// Act
	entities := template_variant_model.ToUniformPlacementAnchorEntities(models)

	// Assert
	expected := []template_entity.UniformPlacementAnchor{
		{Type: "Zone", Weight: 1, ZoneName: "Spawn-B"},
		{Type: "Zone", Weight: 2, ZoneName: "Side-D"},
	}
	assert.Equal(t, expected, entities)
}

func TestWhenThereAreNoAnchors_TheNilSliceStaysNilOnTheWay(t *testing.T) {
	t.Parallel()
	// Arrange
	var models []template_variant_model.UniformPlacementAnchor

	// Act
	entities := template_variant_model.ToUniformPlacementAnchorEntities(models)

	// Assert
	assert.Nil(t, entities)
}
