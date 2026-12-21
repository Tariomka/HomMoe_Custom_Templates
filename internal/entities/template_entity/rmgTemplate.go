package template_entity

// RmgTemplate represents the top-level template structure for .rmg.json files.
// Mirrors the on-disk schema observed across all bundled `data/ExampleTemplates/*.rmg.json` files.
type RmgTemplate struct {
	Name string `json:"name"`

	GameMode            string `json:"gameMode"`
	Description         string `json:"description"`
	DisplayWinCondition string `json:"displayWinCondition"`

	// Structured lobby description; absent from templates that predate it (AnarchySmall).
	DescriptionBlocks *DescriptionBlocks `json:"descBlocks,omitempty"`

	SizeX int `json:"sizeX"`
	SizeZ int `json:"sizeZ"`

	// Alliance setup: one entry per player spawn, and the optional cap on alliances.
	SpawnInfos        []SpawnInfo `json:"spawnInfos,omitempty"`
	MaxAlliancesCount int         `json:"maxAlliancesCount,omitempty"`

	ValueOverrides []ValueOverride `json:"valueOverrides,omitempty"`

	Orientation *Orientation `json:"orientation,omitempty"`
	Border      *Border      `json:"border,omitempty"`

	GameRules  GameRules   `json:"gameRules"`
	GlobalBans *GlobalBans `json:"globalBans,omitempty"`

	Variants []Variant `json:"variants"`

	ZoneLayouts        []ZoneLayoutDef     `json:"zoneLayouts,omitempty"`
	MandatoryContent   []MandatoryContent  `json:"mandatoryContent,omitempty"`
	ContentCountLimits []ContentCountLimit `json:"contentCountLimits,omitempty"`
	ContentPools       []ContentPool       `json:"contentPools"`
	ContentLists       []ContentList       `json:"contentLists"`
	MetaContent        []MetaContent       `json:"metaContent,omitempty"`
}
