package weightedContent_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model"
	"github.com/stretchr/testify/assert"
)

func TestWhenWeightedContentIsCloned_CloneEqualsTheSource(t *testing.T) {
	t.Parallel()
	// Arrange
	source := template_model.WeightedContent{SID: "mythic_scroll_box", Variant: new(2), Weight: 1}

	// Act
	clone := source.Clone()

	// Assert
	assert.Equal(t, source, clone)
}

func TestWhenTheVariantChangesOnTheClone_SourceKeepsIts(t *testing.T) {
	t.Parallel()
	// Arrange
	source := template_model.WeightedContent{SID: "mythic_scroll_box", Variant: new(2), Weight: 1}
	clone := source.Clone()

	// Act
	*clone.Variant++

	// Assert
	assert.Equal(t, 2, *source.Variant)
}

// An entry that applies to every variant carries no index, and must stay that way.
func TestWhenThereIsNoVariant_TheCloneHasNoneEither(t *testing.T) {
	t.Parallel()
	// Arrange
	source := template_model.WeightedContent{SID: "random_item_common", Weight: 100}

	// Act
	clone := source.Clone()

	// Assert
	assert.Nil(t, clone.Variant)
}
