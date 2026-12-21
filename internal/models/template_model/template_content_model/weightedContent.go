package template_content_model

import (
	"github.com/Tariomka/hommoe_custom_templates/internal/entities/template_entity"
	"github.com/Tariomka/hommoe_custom_templates/internal/helpers"
)

type WeightedContent struct {
	template_entity.WeightedContent
}

func (this WeightedContent) Clone() WeightedContent {
	clone := this
	clone.Variant = helpers.ClonePointer(this.Variant)
	return clone
}
