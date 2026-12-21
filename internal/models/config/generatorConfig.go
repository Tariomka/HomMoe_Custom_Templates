package config

import (
	"github.com/Tariomka/hommoe_custom_templates/internal/models/neutral_zone"
	"github.com/Tariomka/hommoe_custom_templates/internal/models/template_model"
	"github.com/Tariomka/hommoe_custom_templates/internal/registry"
)

const defaultTemplateName = "Custom Template"

type GeneratorConfig struct {
	TemplateName string
	GameMode     string // [registry.gameModes]
	PlayerCount  int    // 2..8
	MapSize      int    // raw map size in tiles (e.g. 160). sizeX = sizeZ = MapSize.

	HeroSettings HeroSettings

	NoDirectPlayerConnections bool // isolate player zones from each other
	RandomPortals             bool
	MaxPortalConnections      int
	SpawnRemoteFootholds      bool
	RemoteFootholdCount       int
	GenerateRoads             bool
	MatchPlayerCastleFactions bool

	BannedItems    []BanEntry
	BannedMagics   []BanEntry
	ValueOverrides []ValueOverrideEntry

	Bonuses []BonusEntry

	Topology          MapTopology
	ZoneConfiguration ZoneConfig

	FactionLawsExpPercent int // 25..200 (1.0 baseline = 100)
	AstrologyExpPercent   int

	GameEndConditions   *GameEndConditions
	GladiatorArenaRules *GladiatorArenaRules
	TournamentRules     *TournamentRules

	PlayerZoneMandatoryContent    []template_model.MandatoryContentItem
	LowestNeutralMandatoryContent []template_model.MandatoryContentItem
	LowNeutralMandatoryContent    []template_model.MandatoryContentItem
	MediumNeutralMandatoryContent []template_model.MandatoryContentItem
	HighNeutralMandatoryContent   []template_model.MandatoryContentItem
	HubZoneMandatoryContent       []template_model.MandatoryContentItem
}

func NewGeneratorConfig() *GeneratorConfig {
	return &GeneratorConfig{
		TemplateName: defaultTemplateName,
		GameMode:     registry.GetGameModeValues().Classic,
		PlayerCount:  2,
		MapSize:      160,
		HeroSettings: HeroSettings{
			HeroCountMin:       4,
			HeroCountMax:       8,
			HeroCountIncrement: 1,
		},
		SpawnRemoteFootholds:  true,
		RemoteFootholdCount:   1,
		GenerateRoads:         true,
		MaxPortalConnections:  32,
		Topology:              TopologyCircles,
		FactionLawsExpPercent: 100,
		AstrologyExpPercent:   100,
		ZoneConfiguration: ZoneConfig{
			PlayerZoneCastles:           1,
			NeutralZoneCastles:          1,
			AbandonedOutpostCount:       1,
			ResourceDensityPercent:      100,
			StructureDensityPercent:     100,
			NeutralStackStrengthPercent: 100,
			BorderGuardStrengthPercent:  100,
			PlayerZoneSize:              1.0,
			NeutralZoneSize:             1.0,
			HubZoneSize:                 1.0,
			GuardRandomization:          0.05,
			Advanced:                    AdvancedSettings{},
		},
		GameEndConditions: &GameEndConditions{
			VictoryCondition: registry.GetWinningConditionValues().Standard,
			LostStartCityDay: 3,
			CityHoldDays:     6,
		},
		GladiatorArenaRules: &GladiatorArenaRules{DaysDelayStart: 30, CountDay: 3},
		TournamentRules: &TournamentRules{
			FirstTournamentDay: 14,
			Interval:           7,
			PointsToWin:        2,
			SaveArmy:           true,
		},
	}
}

func (this *GeneratorConfig) IsTournamentMode() bool {
	return (this.TournamentRules != nil && this.TournamentRules.Enabled) ||
		(this.GameEndConditions != nil && this.GameEndConditions.VictoryCondition == registry.GetWinningConditionValues().Tournament)
}

func (this *GeneratorConfig) IsGladiatorArenaMode() bool {
	return (this.GladiatorArenaRules != nil && this.GladiatorArenaRules.Enabled) ||
		this.GetVictoryCondition() == registry.GetWinningConditionValues().FinalBattle
}

func (this *GeneratorConfig) IsCityHoldMode() bool {
	return this.GameEndConditions != nil &&
		(this.GameEndConditions.CityHold || this.GameEndConditions.VictoryCondition == registry.GetWinningConditionValues().CityHold)
}

func (this *GeneratorConfig) IsHubCityToHold() bool {
	return this.Topology == TopologyGeometricHub && this.IsCityHoldMode()
}

func (this *GeneratorConfig) IsSingleHeroMode() bool {
	return this.GameMode == registry.GetGameModeValues().SingleHero
}

func (this *GeneratorConfig) HasNonDeterministicLayout() bool {
	return this.Topology == TopologyRandom || this.RandomPortals
}

func (this *GeneratorConfig) GetVictoryCondition() string {
	if this.GameEndConditions != nil {
		return this.GameEndConditions.VictoryCondition
	}

	return registry.GetWinningConditionValues().Standard
}

func (this *GeneratorConfig) GetHeroSettings() HeroSettings {
	if this.IsSingleHeroMode() {
		return HeroSettings{
			HeroCountMin:       1,
			HeroCountMax:       1,
			HeroCountIncrement: 1,
		}
	}
	return this.HeroSettings
}

func (this *GeneratorConfig) GetGameEndConditions() GameEndConditions {
	if this.GameEndConditions != nil {
		return *this.GameEndConditions
	}

	return GameEndConditions{
		VictoryCondition: registry.GetWinningConditionValues().Standard,
		LostStartCityDay: 3,
		CityHoldDays:     6,
	}
}

func (this *GeneratorConfig) GetGladiatorArenaRules() GladiatorArenaRules {
	if this.GladiatorArenaRules != nil {
		return *this.GladiatorArenaRules
	}

	return GladiatorArenaRules{}
}

func (this *GeneratorConfig) GetTournamentRules() TournamentRules {
	if this.TournamentRules != nil {
		return *this.TournamentRules
	}

	return TournamentRules{}
}

func (this *GeneratorConfig) GetNeutralMandatoryContent(
	quality neutral_zone.Quality) []template_model.MandatoryContentItem {
	switch quality {
	case neutral_zone.QualityHighest:
		return this.HubZoneMandatoryContent
	case neutral_zone.QualityHigh:
		return this.HighNeutralMandatoryContent
	case neutral_zone.QualityMedium:
		return this.MediumNeutralMandatoryContent
	case neutral_zone.QualityLow:
		return this.LowNeutralMandatoryContent
	case neutral_zone.QualityLowest:
		return this.LowestNeutralMandatoryContent
	case neutral_zone.QualityUnknown:
		fallthrough
	default:
		return nil
	}
}

func (this *GeneratorConfig) EnsureNameExists() {
	if this.TemplateName == "" {
		this.TemplateName = defaultTemplateName
	}
}
