package template_rule_entity

// SpawnInfo assigns a player spawn (e.g. "Player1") to an alliance.
// AllianceIndex is -1 when the player starts without an alliance.
type SpawnInfo struct {
	Spawn            string `json:"spawn"`
	AllianceIndex    int    `json:"allianceIndex"`
	IsAllianceLocked bool   `json:"isAllianceLocked"`
}
