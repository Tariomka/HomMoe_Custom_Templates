package descriptionBlocks_test

import (
	"testing"

	"github.com/Tariomka/hommoe_custom_templates/internal/entities/template_entity"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
)

func TestWhenDescriptionBlocksAreCloned_CloneEqualsTheSource(t *testing.T) {
	t.Parallel()
	// Arrange
	source := newDescriptionBlocks()

	// Act
	clone := source.Clone()

	// Assert
	assert.Equal(t, source, clone)
}

func TestWhenABlockTypeChangesOnTheClone_SourceKeepsIts(t *testing.T) {
	t.Parallel()
	// Arrange
	source := newDescriptionBlocks()
	clone := source.Clone()

	// Act
	clone.Blocks[0].Type = gofakeit.Word()

	// Assert
	assert.Equal(t, newDescriptionBlocks(), source)
}

func TestWhenABlockParameterChangesOnTheClone_SourceKeepsIts(t *testing.T) {
	t.Parallel()
	// Arrange
	source := newDescriptionBlocks()
	clone := source.Clone()

	// Act
	clone.Blocks[0].Parameters[0] = gofakeit.Word()

	// Assert
	assert.Equal(t, newDescriptionBlocks(), source)
}

// nil and empty are different on the wire, so cloning must not turn one into the other.
func TestWhenThereAreNoBlocks_TheNilSliceStaysNil(t *testing.T) {
	t.Parallel()
	// Arrange
	source := template_model.DescriptionBlocks{}

	// Act
	clone := source.Clone()

	// Assert
	assert.Nil(t, clone.Blocks)
}

func newDescriptionBlocks() template_model.DescriptionBlocks {
	return template_model.DescriptionBlocks{
		Blocks: []template_entity.DescriptionBlock{
			{Type: "text", Parameters: []string{"templates_description"}},
			{Type: "spacer"},
		},
	}
}
