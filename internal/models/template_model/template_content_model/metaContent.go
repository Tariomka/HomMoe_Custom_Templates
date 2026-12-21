package template_content_model

import "github.com/Tariomka/hommoe_custom_templates/internal/helpers"

type MetaContent struct {
	Name    string
	Value   int
	Content []WeightedContent
}

func (this MetaContent) Clone() MetaContent {
	clone := this
	clone.Content = helpers.MapSlice(this.Content, WeightedContent.Clone)
	return clone
}
