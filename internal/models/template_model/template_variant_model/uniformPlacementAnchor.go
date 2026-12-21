package template_variant_model

import (
	"github.com/Tariomka/hommoe_custom_templates/internal/entities/template_entity"
	"github.com/Tariomka/hommoe_custom_templates/internal/helpers"
)

type UniformPlacementAnchor struct {
	template_entity.UniformPlacementAnchor
}

func ToUniformPlacementAnchorModels(entities []template_entity.UniformPlacementAnchor) []UniformPlacementAnchor {
	return helpers.MapSlice(entities, func(entity template_entity.UniformPlacementAnchor) UniformPlacementAnchor {
		return UniformPlacementAnchor{UniformPlacementAnchor: entity}
	})
}

func ToUniformPlacementAnchorEntities(models []UniformPlacementAnchor) []template_entity.UniformPlacementAnchor {
	return helpers.MapSlice(models, func(model UniformPlacementAnchor) template_entity.UniformPlacementAnchor {
		return model.UniformPlacementAnchor
	})
}
