package template_description_model

import (
	"slices"

	"github.com/Tariomka/hommoe_custom_templates/internal/entities/template_entity"
	"github.com/Tariomka/hommoe_custom_templates/internal/helpers"
)

type DescriptionBlocks struct {
	template_entity.DescriptionBlocks
}

func (this DescriptionBlocks) Clone() DescriptionBlocks {
	clone := this
	clone.Blocks = helpers.MapSlice(
		this.Blocks,
		func(block template_entity.DescriptionBlock) template_entity.DescriptionBlock {
			block.Parameters = slices.Clone(block.Parameters)
			return block
		})
	return clone
}
