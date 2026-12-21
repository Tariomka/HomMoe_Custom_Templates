package template_variant_model

import (
	"slices"

	"github.com/Tariomka/hommoe_custom_templates/internal/entities/template_entity"
	"github.com/Tariomka/hommoe_custom_templates/internal/helpers"
)

type MainObject struct {
	Type  string
	Spawn string
	Owner string

	RemoveGuardIfHasOwner bool

	GuardChance          float64
	GuardValue           int
	GuardRandomization   float64
	GuardWeeklyIncrement float64

	BuildingsConstructionSid string
	BuildingsBanSid          string

	Faction  *TypedRef
	Factions []string

	Placement     string
	PlacementArgs []string

	UniformPlacementAnchors []UniformPlacementAnchor

	HoldCityWinCon bool

	IsKeyObject bool

	EnableWeeklyUnitIncrement bool
	InitialUnitIncrement      int
}

func (this MainObject) Clone() MainObject {
	clone := this
	clone.Faction = helpers.MapPointer(this.Faction, TypedRef.Clone)
	clone.Factions = slices.Clone(this.Factions)
	clone.PlacementArgs = slices.Clone(this.PlacementArgs)
	clone.UniformPlacementAnchors = slices.Clone(this.UniformPlacementAnchors)
	return clone
}

func ToMainObjectModel(entity template_entity.MainObject) MainObject {
	return MainObject{
		Type:                      entity.Type,
		Spawn:                     entity.Spawn,
		Owner:                     entity.Owner,
		RemoveGuardIfHasOwner:     entity.RemoveGuardIfHasOwner,
		GuardChance:               entity.GuardChance,
		GuardValue:                entity.GuardValue,
		GuardRandomization:        entity.GuardRandomization,
		GuardWeeklyIncrement:      entity.GuardWeeklyIncrement,
		BuildingsConstructionSid:  entity.BuildingsConstructionSid,
		BuildingsBanSid:           entity.BuildingsBanSid,
		UniformPlacementAnchors:   ToUniformPlacementAnchorModels(entity.UniformPlacementAnchors),
		Faction:                   helpers.MapPointer(entity.Faction, ToTypedRefModel),
		Factions:                  entity.Factions,
		Placement:                 entity.Placement,
		PlacementArgs:             entity.PlacementArgs,
		HoldCityWinCon:            entity.HoldCityWinCon,
		IsKeyObject:               entity.IsKeyObject,
		EnableWeeklyUnitIncrement: entity.EnableWeeklyUnitIncrement,
		InitialUnitIncrement:      entity.InitialUnitIncrement,
	}
}

func ToMainObjectEntity(model MainObject) template_entity.MainObject {
	return template_entity.MainObject{
		Type:                      model.Type,
		Spawn:                     model.Spawn,
		Owner:                     model.Owner,
		RemoveGuardIfHasOwner:     model.RemoveGuardIfHasOwner,
		GuardChance:               model.GuardChance,
		GuardValue:                model.GuardValue,
		GuardRandomization:        model.GuardRandomization,
		GuardWeeklyIncrement:      model.GuardWeeklyIncrement,
		BuildingsConstructionSid:  model.BuildingsConstructionSid,
		BuildingsBanSid:           model.BuildingsBanSid,
		UniformPlacementAnchors:   ToUniformPlacementAnchorEntities(model.UniformPlacementAnchors),
		Faction:                   helpers.MapPointer(model.Faction, ToTypedRefEntity),
		Factions:                  model.Factions,
		Placement:                 model.Placement,
		PlacementArgs:             model.PlacementArgs,
		HoldCityWinCon:            model.HoldCityWinCon,
		IsKeyObject:               model.IsKeyObject,
		EnableWeeklyUnitIncrement: model.EnableWeeklyUnitIncrement,
		InitialUnitIncrement:      model.InitialUnitIncrement,
	}
}

func ToMainObjectModels(entities []template_entity.MainObject) []MainObject {
	return helpers.MapSlice(entities, ToMainObjectModel)
}

func ToMainObjectEntities(models []MainObject) []template_entity.MainObject {
	return helpers.MapSlice(models, ToMainObjectEntity)
}
