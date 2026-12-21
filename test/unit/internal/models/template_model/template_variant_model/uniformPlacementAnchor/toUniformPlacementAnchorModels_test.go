package uniformPlacementAnchor_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/entities/template_entity"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model/template_variant_model"
	"github.com/stretchr/testify/assert"
)

func TestWhenAnchorsAreLifted_EveryAnchorIsCarriedAcross(t *testing.T) {
	t.Parallel()
	// Arrange
	entities := []template_entity.UniformPlacementAnchor{
		{Type: "Zone", Weight: 1, ZoneName: "Spawn-A"},
		{Type: "Zone", Weight: 0.5, ZoneName: "Side-C"},
	}

	// Act
	models := template_variant_model.ToUniformPlacementAnchorModels(entities)

	// Assert
	expected := []template_variant_model.UniformPlacementAnchor{
		{Type: "Zone", Weight: 1, ZoneName: "Spawn-A"},
		{Type: "Zone", Weight: 0.5, ZoneName: "Side-C"},
	}
	assert.Equal(t, expected, models)
}

// nil and empty are different on the wire - absent versus [] - so lifting must
// not normalise one into the other.
func TestWhenThereAreNoAnchors_TheNilSliceStaysNil(t *testing.T) {
	t.Parallel()
	// Arrange
	var entities []template_entity.UniformPlacementAnchor

	// Act
	models := template_variant_model.ToUniformPlacementAnchorModels(entities)

	// Assert
	assert.Nil(t, models)
}
