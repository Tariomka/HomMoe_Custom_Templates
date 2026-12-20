# Game data inventory

Reference copy of the **Heroes of Might and Magic: Olden Era** data files that a
random map template (`.rmg.json`) can point at. The files are extracted from the
game's `Core.zip` and are stored here byte for byte.

Nothing in the application reads this folder: no code loads it and nothing is
embedded from it. It exists so that the values in
[internal/registry/](../../internal/registry/) and the fields of
[internal/entities/template_entity/](../../internal/entities/template_entity/)
can be checked against what the game actually ships.

Current content: **291 files, 3.94 MB, 63 folders** (`DB` 179 files / 2.10 MB,
`GeneratorData` 112 files / 1.84 MB). Counts below were taken against the 67
templates in [data/ExampleTemplates/](../ExampleTemplates/).

## Rules

- **Never edit, reformat or rename a file here.** A file is either the game's
  original or it is deleted. See `AGENTS.md` §2.1.
- **Keep the game's folder layout.** The paths mirror `Core.zip`, which is what
  makes a new data drop diffable against this one.
- **No empty folders.** Git does not track them, so they only appear locally
  after a careless extraction.

## What belongs here

A file stays when it meets one of these:

1. A template names one of its ids directly: a content pool, an include list, an
   object sid, an item, a spell, a building preset, a bonus.
2. It defines what such an id means for map generation: guard and goods values
   of an object, the buildings behind a preset, the lists a pool includes.
3. It enumerates a value set the registry mirrors: factions, biomes, water
   types, difficulty baselines, alliances.

Everything else is out, however interesting: audio, UI and client
configuration, battle and hero mechanics, the arena game mode, campaign
content, map decoration, and the generator's internal encounter shapes.

## Layout

```text
GameData/
├── DB/                               game database
│   ├── biomes_info.json              biome -> faction
│   ├── data.json                     factions, tiers, global bans
│   ├── difficulties*.json            difficulty baselines (3 files)
│   ├── alliences/                    alliance definitions (folder name is the game's spelling)
│   ├── buildings_bans/               town building ban lists
│   ├── buildings_constructions/      town building presets
│   ├── items/
│   │   ├── item_sets/                artifact sets
│   │   └── items/                    artifacts and scrolls, one file per slot
│   ├── magics/                       spells per school, battle and world
│   ├── map/
│   │   ├── objects/                  placeable map objects
│   │   └── waters/                   water types
│   ├── map_bonuses/                  start bonus types
│   ├── market_items/                 artifact prices
│   └── objects_logic/                behaviour and values per object sid
│       ├── cities/                   town logic per faction
│       ├── event_banks/              visitable banks, grouped by reward kind
│       └── <one folder per object kind>/
└── GeneratorData/                    random map generator data
    ├── generator_config.json
    ├── generator_schema_advanced_settings.json
    ├── generator_schema_debug_start.json
    ├── generator_stats_config.json
    ├── content_lists/                include lists
    ├── content_pools/                content pools
    │   └── random_pools/
    │       └── classic_version/
    └── zone_layouts/                 default zone layout
```

## GeneratorData

| Path | Files | Entries | Defines | Template field | Registry |
| --- | --- | --- | --- | --- | --- |
| `content_pools/` | 63 | 466 pools | `name`, `valueDistribution` (`priceBounds`, `weights`), `groups[]` (`weight`, `includeLists`, `content[]`), `bans` | `variants[].zones[].guardedContentPool[]`, `unguardedContentPool[]`, `resourcesContentPool[]` | `resourcesContentPoolValues.go` |
| `content_pools/random_pools/classic_version/` | 12 | 96 pools | `classic_template_pool_random_*`, guarded and unguarded, tiers t0 to t5 | same pool fields | `guardedContentPoolValues.go`, `unguardedContentPoolValues.go` |
| `content_pools/random_pools/` | 14 | 106 pools | `template_pools_random_*` (current, non-classic generation) | same pool fields; unused by the examples | none |
| `content_lists/` | 18 | 225 lists | `name`, `content[]` (`sid`, `weight`) | `mandatoryContent[].content[].includeLists[]`, `contentCountLimits[].limits[].includeLists[]` | `contentIncludeListValues.go` |
| `zone_layouts/default_zone_layouts.json` | 1 | 1 layout | every zone layout field with the game's default value | shape of `zoneLayouts[]` | `layoutValues.go` |
| `generator_config.json` | 1 | 12 + 15 + 7 + 7 | `metaObjects` (`random_item_*`, `random_hire_1..7` with `value`, `guardValue`), `portals`, `waterForBiome`, `resourceByMine` | `mandatoryContent[].content[].sid`, `valueOverrides[].sid`, `contentCountLimits[].limits[].sid` | `mapObjectInteractableValues.go`, `mapObjectArtifactValues.go` |
| `generator_schema_advanced_settings.json` | 1 | 12 settings | in-game "advanced settings" sliders: `sid`, the `contentLists` each one scales, `levels` | none; explains what the lobby does to include lists | none |
| `generator_schema_debug_start.json` | 1 | 1 | the generator's own start parameters (size, factions, win conditions, richness) | none; lists the lobby-side inputs a template does not carry | none |
| `generator_stats_config.json` | 1 | 111 sids | `statSids`: the objects the generator reports statistics for | none | none |

Every pool and include list named by an example template resolves here: 228
guarded, 222 unguarded and 13 resource pools, and 49 + 14 include lists.

Pools that no example uses yet (`template_marathon_pools.json`,
`template_sprint_pools.json`, `template_prison_pools.json`,
`template_mlyn_pools.json`, `template_symbiosis_pools.json`, the
`random_pools/template_pools_random_*` set and the three default pool files) are
kept on purpose: they are valid pool names a new template may reference.

## DB

| Path | Files | Entries | Defines | Template field | Registry |
| --- | --- | --- | --- | --- | --- |
| `map/objects/3_resources.json` | 1 | 10 | resource pickups | object sid fields (below) | `mapObjectResourceValues.go` |
| `map/objects/4_interactables.json` | 1 | 323 | every visitable object: mines, banks, dwellings, towns, portals | object sid fields | `mapObjectInteractableValues.go` |
| `map/objects/6_artifacts.json` | 1 | 182 | artifact and scroll pickups | object sid fields, `globalBans.items[]` | `mapObjectArtifactValues.go` |
| `objects_logic/**` | 129 | one file or entry per sid | `goodsValue`, `customGuardValue`, `aiValue`, reward `variants` (total includes the two rows below) | the values behind `valueOverrides[]` | `mapObjectInteractableValues.go`, `mapObjectResourceValues.go` |
| `objects_logic/items/artifacts.json` | 1 | 183 | `goodsValue` per artifact | `globalBans.items[]` | `mapObjectArtifactValues.go` |
| `objects_logic/cities/` | 6 | 6 towns | town logic per faction; the only definition of the `Build_*` building ids | resolves the ids inside building presets and ban lists | `mapObjectInteractableValues.go` |
| `items/items/` | 13 | 332 | artifacts and scrolls per slot: `rarity`, `goodsValue`, `bonuses` | `globalBans.items[]`, `gameRules.bonuses[].parameters[]` | `mapObjectArtifactValues.go` |
| `items/item_sets/item_sets.json` | 1 | 25 | artifact sets (`itemsInSet`) | none; groups the items above | none |
| `market_items/market_items.json` | 1 | 158 | `costInGold`, `rollChance` per artifact | none; price reference | `mapObjectArtifactValues.go` |
| `magics/` | 15 | 131 | spells per school (day, night, primal, space, neutral), battle and world | `globalBans.magics[]`, `gameRules.bonuses[].parameters[]` | `spellSidValues.go`, `spellSchoolTypeValues.go` |
| `buildings_constructions/` | 7 | 35 presets | `id`, `buildings[]` (`sid`, `isConstructed`, `level`) | `variants[].zones[].mainObjects[].buildingsConstructionSid` | `buildingsConstructionSidValues.go` |
| `buildings_bans/` | 2 | 6 ban lists | `id`, `buildings[]` (`sid`, `level`) | `variants[].zones[].mainObjects[].buildingsBanSid` | none |
| `map_bonuses/map_bonuses.json` | 1 | 8 bonus types | `id`, `type`, `receiversFilters` (`start_hero`, `all_heroes`), `defaultParameters` | `gameRules.bonuses[].sid`, `.receiverFilter`, `.parameters[]` | `bonusSidValues.go`, `bonusReceiversFilterValues.go` |
| `map/waters/waters.json` | 1 | 7 | water types by `name` | `variants[].border.waterType` | `waterTypeValues.go` |
| `biomes_info.json` | 1 | 7 | biome names and the faction each belongs to | `zoneBiome`, `contentBiome`, `metaObjectsBiome` `.args[]` | none (the registry holds the selector types, not the names) |
| `data.json` | 1 | n/a | `fractions`, `availableFractions`, `tiers`, the game-wide `bannedItems`, `campaignHeroes` | `mainObjects[].faction.args[]` | none (same) |
| `difficulties.json`, `difficulties_lobby.json`, `difficulties_lobby_solo.json` | 3 | 5 + 24 + 24 | start resources and neutral power per difficulty; six lobby presets each for economy, squad, guard and AI | none; the baseline that template bonuses add to | none |
| `alliences/alliances.json` | 1 | 12 | alliance `id`, `icon`, `name` | `spawnInfos[].allianceIndex`, `spawnInfos[].isAllianceLocked`, `maxAlliancesCount` | none yet |

"Object sid fields" are `mandatoryContent[].content[].sid`,
`contentCountLimits[].limits[].sid`, `valueOverrides[].sid`,
`contentPools[].groups[].content[].sid` and the `Sid` rule arguments in
`rules[].args[]`.

`objects_logic/` holds one folder per object kind. `event_banks/` (83 files) is
split by reward: `buff_banks`, `exp_banks`, `guarded_res_banks`,
`guarded_unit_banks`, `hero_res_banks`, `magic_banks`, `resource_banks`,
`skill_banks`, `stats_banks`, `vision_banks`. The remaining folders
(`chests`, `hires`, `res_mines`, `portals`, `prisons`, `taverns`, and so on)
carry one to six files each. The `todo/` folder name is the game's own.

A few objects are kept although no pool, list or example uses them
(`fairy_ring`, `shroom_of_growth`, `testing_grounds`, `underground_lair`,
`vanguard`, `unit_trade_lab_*`, `block`, `gladiator_arena`): they are defined in
`4_interactables.json`, so a template can place them by sid.

## What the game data does not define

These template values have no source in this folder. They are either defined by
the template itself or come from game files that were never extracted.

| Template field | Values | Where it comes from |
| --- | --- | --- |
| `globalBans.heroes[]` | `human_hero_1`, `necro_hero_7`, ... (18 distinct) | hero definitions are not part of the extraction |
| `globalBans.skills[]` | `skill_logistic`, `skill_siege` | skill definitions are not part of the extraction |
| `zoneLayouts[].name`, `zones[].layout` | 24 names | defined inside each template |
| `contentPools[].name`, `zones[].matched*ContentPool[]` | `content_pool_Exodus_*`, `content_pool_JC_*` | defined inside each template |
| `metaContent[].name` and the `metaContent_*` sids | 27 sids, 2 templates | defined inside each template |
| `roads[].type` | `Dirt`, `Stone` | engine enum |
| `buildingsConstructionSid` | `extra_poor_buildings_construction` | used by a template, defined nowhere; the other 29 resolve |
| bonus resource names | `gold`, `alchemicalDust`, `crystals`, ... | appear only as parameter values and in `difficulties.json` |
| rule, placement, connection, biome and faction selector types | `MainObject`, `Crossroads`, `FromList`, `Portal`, ... | engine enums, mirrored in the registry |
| `descBlocks.blocks[].type`, `displayWinCondition` | `text`, `spacer`, `win_con`, ... | UI keys |

## References that lead out of this folder

The kept files still mention ids whose definitions were removed. That is
expected, not damage:

- `4_interactables.json` defines 97 campaign object sids whose logic files are
  gone.
- Spells, items and banks name buff ids (`*_buff`, `magic_*_effect_*`) from the
  removed battle and hero buff tables.
- Town logic, dwellings and banks name unit sids; unit definitions were never
  extracted.
- `name`, `desc` and `icon` fields are localisation and asset keys.

## Removed in the cleanup

837 files (2.69 MB) and 373 empty folders were removed. A later data drop will
bring these back; delete them again.

| Group | Files | Removed paths | Why |
| --- | --- | --- | --- |
| Encounter shapes | 642 | `GeneratorData/encounter_templates/` | generator internals: guard, building and pickup placement on 2x2 to 7x6 grids. A template cannot name one. |
| Campaign | 117 | `DB/objects_logic/event_banks/campaign_objects/`; `M*` and `custom_maps` building presets; `M*`, `Tutorial*` and `custom_maps` ban lists | campaign and handmade-map content |
| Battle and hero mechanics | 33 | `DB/buffs/`, `heroes_buffs/`, `logic_global_buffs/`, `logic_side_buffs/`, `world_magic_cast_info/`, `buildings_settings/`, `items/containers/`; `necromancy`, `hero_stats_limits`, `reward_golden_egg`, `reward_units_container`, `resources_exchange` | runtime effects, not map generation |
| Audio | 12 | `DB/*_sounds.json` | sound tables |
| UI and client | 9 | `clips_info`, `system_camera_points`, `matchmaking_config`, `pickGame`, `quickStart`, `diplomacy_info`, `side_exp_info`, `groups_configs`, `DB/statistics/` | client configuration |
| Test files and orphans | 8 | `magics/test_magics.json`, `content_pools/test_content_pool.json`, `content_lists/test_content_lists.json`, `map/objects/5_fxs|7_spawns|8_test|9_blocks.json`, `objects_logic/res/resources_camps.json` | developer test data; ids used by nothing kept |
| Arena mode | 5 | `DB/arenaGame.json`, `ai_pick/`, `arenas/` | separate game mode |
| Map stubs | 5 | `DB/map/cliffs`, `rivers`, `roads`, `tiles`, `trigger_zones` | placeholder entries (`test Road`, `Test River`) |
| Calendar | 3 | `DB/weeks/`, `weeks_info.json` | week and month events |
| Map decoration | 3 | `GeneratorData/generator_environment_assets.json`, `map/objects/1_environments.json`, `2_animals.json` | obstacle and tileset lists per biome |

## Updating from a new game version

1. Extract `DB/` and `GeneratorData/` from `Core.zip` over this folder without
   touching file contents.
2. Delete the groups listed under "Removed in the cleanup", then any new file
   that fails the test in "What belongs here".
3. Remove the empty folders.
4. Re-check that every pool, include list and object sid used by
   [data/ExampleTemplates/](../ExampleTemplates/) still resolves, then compare
   the changed files against [internal/registry/](../../internal/registry/).
5. Update the counts and tables in this document.
