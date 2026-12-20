package metaContent_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model"
	"github.com/stretchr/testify/assert"
)

func TestWhenMetaContentIsCloned_CloneEqualsTheSource(t *testing.T) {
	t.Parallel()
	// Arrange
	source := newMetaContent()

	// Act
	clone := source.Clone()

	// Assert
	assert.Equal(t, source, clone)
}

func TestWhenAnEntryWeightChangesOnTheClone_SourceKeepsIts(t *testing.T) {
	t.Parallel()
	// Arrange
	source := newMetaContent()
	clone := source.Clone()

	// Act
	clone.Content[0].Weight++

	// Assert
	assert.Equal(t, newMetaContent(), source)
}

func TestWhenAnEntryVariantChangesOnTheClone_SourceKeepsIts(t *testing.T) {
	t.Parallel()
	// Arrange
	source := newMetaContent()
	clone := source.Clone()

	// Act
	*clone.Content[0].Variant++

	// Assert
	assert.Equal(t, newMetaContent(), source)
}

func newMetaContent() template_model.MetaContent {
	return template_model.MetaContent{
		Name:  "metaContent_items_common",
		Value: 3000,
		Content: []template_model.WeightedContent{
			{SID: "random_item_common", Variant: new(1), Weight: 100},
		},
	}
}
