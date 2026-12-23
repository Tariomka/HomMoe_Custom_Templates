# Carry-forward: the next job is the AuroraRMG investigation; Batches A–P, the Gio pin and the snap rework are done

Date: 2026-12-23 (night).

Everything the previous review asked for is finished and committed by the owner on
`AD/vector_arithmetics`, which he is about to merge to `master`: Batch P (`10e5f0a7`), the Gio
pin that fixes mouse drags on scaled Windows displays (`3135ea49`), the zone editor snap
rework (`6e4ef417`). The pipeline is green and the owner confirmed both fixes in the
application.

**The next session starts a new job: investigate the fan project AuroraRMG, document it, and
turn what the owner picks from it into a new backlog for this project (§3).** No code is
planned or touched for it.

Durable records, in order of authority: [AGENTS.md](../AGENTS.md),
[owner_findings.md](backlog/owner_findings.md) (the owner's open backlog) and
[test_observations.md](backlog/test_observations.md). **The GPT-6 Astra review document is
deleted** (owner, 2026-12-23): all 33 of its findings are fixed. Its last version stays in
Git: `git show 6e4ef417:.agent/backlog/review-gpt-6-astra-09-07.md`. What it held that still
binds (settled behaviour, rejections, the in-game validation queue) is repeated in this file,
which makes this file the only tracked record of those decisions besides AGENTS.md.

## 1. Session goal

**This session (2026-12-23):** the snap rework of the zone editor (committed by the owner);
a check that nothing is left in the review backlog (nothing is); two corrections in the
owner's backlog; this handoff for the new job.

**Next session:** the AuroraRMG investigation. In the owner's words, in substance: more ideas
and implementations keep appearing in the fan community for what the in-game template
generator lacks. He wants the **entire** AuroraRMG project investigated to find all the
functionality, game template values, generation features and implementation differences that
are missing from this project or differ from it, and that could be added or updated here.

## 2. Fixes applied

Nothing in code since the snap rework. For the record, the fixes of this branch:

- **The snap no longer depends on map order** (`6e4ef417`): of two equally near guides the
  lower one is always held.
- **Mouse drags on a scaled Windows display** (`3135ea49`): Gio `v0.10.3` regression, fixed by
  pinning the upstream commit `c170b581`.

One record was corrected:

- **The Fractal note was wrong in the earlier handoffs.** With 8 players and 1 neutral zone
  the generator does not pick different pairs: zones and connections are identical every
  time, and only the order of `Bridge-B-C` and `Bridge-G-H` in the connection list swaps, in
  about one generation out of eight (76 of 600, measured by hashing the whole template;
  comparing sorted names hides it). Manual edit deltas index connections by name, so they
  should not be affected (not tested). The cause is not traced. It is now an entry in
  [owner_findings.md](backlog/owner_findings.md).

## 3. Features added / changed

### The next job: AuroraRMG (owner request, 2026-12-23; nothing started)

**What it is.** [AuroraRMG](https://github.com/sany86russ/AuroraRMG) is a fan fork of
[Olden-Era---Template-Generator](https://github.com/KhanDevelopsGames/Olden-Era---Template-Generator/)
by KhanDevelopsGames, the project that inspired this one. The owner has it checked out next to
this repository: **`..\AuroraRMG`** (here `D:\Git\some_personal_shit\AuroraRMG`).

**What the owner wants, in order:**

1. **An investigation of the whole project and a full summary document of it:** every piece
   of functionality, the game template values it knows, its generation features, and how its
   implementation differs from this project.
2. **His selection.** He picks what to add or improve here. Nothing is chosen for him.
3. **A backlog markdown file for this project,** written in detail and in batches, the way
   the deleted review document was: what has to be done here for each selected item.

Implementation comes after that, batch by batch, under the usual protocol (ask, plan, owner
approves, implement, verify, owner commits). The next session is investigation, information
gathering and the backlog document only.

**First look at the checkout (2026-12-23, read-only; facts, not findings):**

| | |
| --- | --- |
| Revision | `5a38ae8` (2026-12-15), branch `main`, 57 commits, clean tree, `origin` is the GitHub URL above |
| Version | `1.13.0`, "Aurora 3 and template repair"; `v1.12.1` added support for Olden Era 0.82.10, `v1.12.0` for 0.81.04 |
| Stack | C#, WPF, `net10.0-windows`; `global.json` asks for SDK 10.0.100. SDK 10.0.116 is installed on this machine, so building and running its tests is possible |
| License | MIT, copyright sany86russ. This project is MIT too |
| Size | 363 tracked files: 203 `.cs`, 21 `.xaml`, 61 `.png`, 54 `.json`, 11 `.md` |
| Main project `Olden Era - Template Editor/` | about 44,700 lines: `Services/` 76 files, 18,400 lines; 55 window and code-behind files in the project root, 18,800 lines; `Models/` 30 files, 4,050 lines; `Localization/` 9 files, 2,400 lines (Russian and English); `Themes/` |
| Largest files | `Services/TemplateGenerator.cs` 3,728 lines; `MainWindow.xaml.cs` 3,692; `TemplateEditorWindow.xaml.cs` 3,416; `MainWindow.xaml` 3,395; `Services/TemplatePreviewPngWriter.cs` 2,441; `Services/Analysis/TemplateCompatibilityValidator.cs` 786 |
| Tests `Olden Era - Template Editor.Tests/` | 53 files, 10,900 lines |
| `ReadyMaps/` | 53 ready `.rmg.json` templates |
| Documentation | `README.en.md` (about 1,150 lines; `README.md` is the Russian original), `docs/release-notes-v1.11.0.md` to `v1.13.0`, `docs/plans/` (`engine-capabilities-08104.md`, a game patch plan, an implementation status, a patch user guide), about 60 UI screenshots in `docs/` |
| Other | `CONTRIBUTORS.md` names a second fork, comm9896/AuroraRMG-main; `scripts/` holds two PowerShell check scripts; `.github/workflows` has tests and release |

**Leads, read off file names and README headings only.** None is verified in source; each is
a place to look, not a finding.

- `Services/Generation/`: `AlliancePlan`, `BattleCalendar`, `Biomes`, `ChampionSpirePlacement`,
  `GenerationProfileApplier`, `GuardReaction`, `RandomTemplateBuilder`, `RoutePlan`,
  `TeamLayoutBuilder`, `TemplateCardBuilder`; plus `TemplateGenerator.cs` and
  `TemplateGenerator.Routes.cs`.
- `Services/Analysis/`: `TemplateBalanceReport` (the README calls it starting fairness, 0 to
  100), `TemplateCompatibilityValidator`, `TemplateRepair` with a graph part,
  `TemplateRoundTripAudit`, `QuickSeedComparison`, `TemplateContentSummary`,
  `PatchAcceptanceSuite`; also `ZoneGraphValidator`.
- `Services/GameData/`: reading the installed game (`GameInstallationService`, `GameCatalog`,
  `GameContentCatalog`, `GamePoolCatalog`, `GameReferenceSnapshot`, `IconResolver`).
- `Services/NativeSchema/`: importing and evaluating native configuration.
- `Services/ContentPools/` and `ContentManagement/`: pool composer and inspector, content,
  distance and rule presets, `SidMapping`.
- `Services/Export/`: ZIP packages, batches, a diagnostic bundle, batch repair.
- Importers: `H3TImporter`, `MapSketchImporter` (image import), `TemplateJsonReader`.
- Models to compare with this project's template schema: `RmgTemplate`, `Variant`, `Zone`,
  `Connection`, `Road`, `MainObject`, `MandatoryContent`, `GameRules`, `KnownValues`,
  `GamePoolData`, `PatchMetadata`, `PatchPresets`, `Presets`,
  `GenerationProfileOptions.Patch08210`, `MapTopology`, `ZoneLayout`.
- Editor tools: connection manager, orientation and border editor, mirror settings, JSON
  preview and edit, bulk edit, template properties, hotkeys, zone copy and paste, seed
  comparison, template repair window, pool creator and viewer, pickers for artifacts, spells,
  bonuses and value overrides.
- README topics: Simple and Advanced modes, alliances and cooperative play, rules and
  calendar, environment, troop growth and AI, 53 built-in presets and 43 legacy ones, victory
  conditions and special modes (City Hold, Tournament, experimental single player), auto-update.

**How it meets this project's open backlog.** Two entries of
[owner_findings.md](backlog/owner_findings.md) already point at it: a Validation tab, to be
modelled on [OldenEraMaps](https://github.com/embrisa/OldenEraMaps/tree/main) and checked
against AuroraRMG, and exposing the newest game template fields. For the second, local notes
exist on the owner's machine: `.agent/memories/template-schema/new-template-fields.md`.

**Proposed method (to be confirmed in the plan, not decided).**

1. Question round with the owner (§8), then a plan file under `.agent/plans/` per AGENTS.md
   §2.4. This job will not fit one session comfortably: about 45,000 lines of C# plus tests
   and documents. The plan file is what makes it resumable.
2. Inventory AuroraRMG by area, read-only, from source: the documentation first (the English
   README, release notes, `docs/plans/engine-capabilities-08104.md`), then models, generation,
   analysis and validation, game data, content, export, editor tools. Cheap models in
   parallel, one self-contained brief per area (AGENTS.md §3.4); synthesis and anything about
   taste on a strong model.
3. Inventory this project at the same granularity, so the comparison has two sides. The local
   notes under `.agent/memories` describe most of it.
4. A comparison per area: in AuroraRMG only, in this project only, in both but different.
5. The summary document. Every claim about AuroraRMG carries a file and line in its checkout
   and the revision; anything taken from its README or release notes and not checked in
   source is marked as such.
6. The owner selects. Then the backlog document: stable item numbers, evidence, what to do
   here, owner decisions needed, verification, and a batch table with dependencies. The
   deleted review is the model for the shape; the prompt it was written from is
   [review-prompt.md](promt_templates/review-prompt.md).

**Constraints specific to this job.**

- `..\AuroraRMG` is someone else's repository: read it, never edit it, never commit in it.
- Nothing in the game can be verified here. A value or feature AuroraRMG ships is evidence
  that its authors use it, not proof the engine honours it. Say which it is.
- AGENTS.md §2.1 holds: `data/`, `internal/entities/template_entity/` and `internal/registry/`
  are read-only. New template values and fields can be proposed in the documents, never
  applied. `ReadyMaps/` files are not copied into `data/` without the owner asking.
- Both projects are MIT. Ideas and values can be taken; copied code or data files need the
  AuroraRMG copyright notice kept. This project is Go, so anything adopted is rewritten.
- AuroraRMG's own comments and its main README are partly Russian.
- The output directory rule (AGENTS.md §2.7) is not open for comparison: whatever AuroraRMG
  does about where templates are saved, this project keeps machine detection and persists
  nothing.

### State of this project

- `AD/vector_arithmetics` holds, ahead of `master`: documentation, Batch P (`data.Vec2`
  operations at 39 call sites), the Gio pin, the snap rework, a cleanup commit.
- **Snap:** `SnapPosition` is one pass over both axes with no slice and no allocation;
  `ZoneEditorSnapResult` is `Position`, `Guide`, `HasGuideX`, `HasGuideY`; `Vec2.Round()` and
  `data.IsIntegerType` exist; the guide overlay is checked by a rendered-pixel test.
- **Gio:** pinned to `gioui.org v0.10.4-0.20261015042732-c170b581d523`, an untagged upstream
  commit. `v0.10.3` breaks every mouse drag on a scaled Windows display. **Before accepting a
  Gio update, confirm it contains upstream `c170b581` and check a mouse drag on a scaled
  display.** A local probe exists on the owner's machine
  (`go run ./.agent/memories/tools/dragprobe 3`; it takes the real mouse for two seconds).
- **Coverage:** 6316 / 8618 statements (73.2885%), 2302 uncovered, measured on the working
  tree the owner then committed as `6e4ef417`. Measure again before relying on it.
### Settled behavior that must stay preserved

Roads and connections:

- The road tri-state: explicit `false` is roadless, explicit `true` is roaded, and `nil` is
  roaded only for explicit Portals (`IsExplicitPortal`). Effective classification never feeds
  `HasRoad` or road policy.
- Explicit Portal flags are preserved exactly, `false` and `nil` included. With settings
  present, road policy overwrites `Road` on every non-explicit-Portal connection, including
  custom, imported, Default, empty, arena and proximity edges.
- Internal castle, object and foothold roads are independent of the between-zone road
  checkbox. Roads-off never disables them and never removes valid Portal approaches; roads-on
  restores eligible target sets rather than connector-record equality.
- A `nil` `EditorState` preserves existing roads and content: policy runs only when the state
  is present.
- Final cleanup is zone-scoped and treats nil or empty mandatory content as authoritative,
  removing only confirmed invalid `MainObject`, incident `Connection` or named
  `MandatoryContent` references.
- The arena marker is never an anchor; spawn anchoring and rebasing of shifted imported
  non-arena anchors stay intact. Sources are cloned before mutation.
- Graph repair reads edges, not roads, and keeps the impossible-isolation fallback.

Rendering and editor:

- The editor legend stays removed. Preview keeps its four-entry key (`Road`, `No road`,
  `Portal`, `Portal without road`).
- PNG roadless strokes apply 50% once per edge through one reusable local mask; the opaque
  raster path, dashes and clipping are unchanged.
- The shared curve builder is the single source of curves for the editor, the Preview and the
  PNG. No per-renderer curve math.
- Hit tests resolve against the live connection list.
- The graph cache keeps its own dirty flag: never fold it into `geometryDirty`, which hit
  tests clear mid-input. Any edit that replaces the zone or connection lists calls
  `markGraphDirty`. The status key is built from the full state, never from only the fields a
  branch drew, otherwise the redraw never settles.
- Effective-mode invalidation, the two-player tournament lock, guard propagation on quality
  change and the Custom guard preset are settled (Batch E).

Topologies:

- The catalogue has seven topologies with Random as the fallback. Retired or unknown saved
  IDs are rejected at load through the blocking validator issue
  (`EditorStateValidationDto.Rejection`, `ErrUnsupportedTopology`) with the document
  unchanged; `""` loads as Random with a warning.
- `Resolve` returns `(creator, bool)` with no fallback; the provider and `Generate` return
  errors. Tournaments are balanced-only. Geometric Hub and the shared hub-zone concepts stay.

Persistence and state:

- Schema 3 with sections (`players`, `neutralZones`, `castles`, `generation`, `gameRules`,
  `content`, `manualEdits`) and typed lists; v0 to v2 still load through `MigrateToV2` then
  `MigrateToV3`. The frozen `editor_state_v1` and `editor_state_v2` packages are data only.
- Manual edits are deltas against a fresh generation. With `generatorVersion: 0` they are the
  derivation-free all-overridden snapshot (`NeedsDerivation()`). Only
  `ManualEditDeltaService.Expand` decodes the compact form. Random and RandomPortals always
  store roads and derive every connection from the editor factory.
- Any change to generator output bumps `common_generator.GeneratorOutputVersion` and
  re-records `test/integration/testdata/generatorOutputHashes.json`
  (`-update-generator-hashes`). A model field added without output change moves only the
  `model` hashes: re-record without a version bump, and only when no `rmg` hash moved.
- A field added to `template_model.Zone` is mirrored in `editor_state.ZoneFieldOverrides`
  (parity test).
- The per-frame regeneration decision receives settings-only clones, never the full state
  with manual edits.
- The output directory is machine-detected with a session-only picker. It is never persisted.

Architecture:

- `internal/services/zone_content` names no DTO; conversion stays in the handlers; new
  content-rule shapes go in `content_rule_model`. Both layering allow-lists only shrink
  (`file_service` for entities, `bonuses` for DTOs).
- Zone-content rows are reached through `drivers.State` (`Get/SetPlayerContentRows`,
  `Get/SetNeutralContentRows(quality)`). The content dialog is live-apply.
- Panels live in `general_panel`, `layout_panel` and `bonuses_panel` behind aliases in
  `app/gui/panels/types.go`. A panel does one `GetStateData` and one `UpdateState` per call
  and hands the snapshot to its private sections. No unit test imports `app/gui/panels`
  itself (it would link `previewPanel.go` into coverage). No `//go:noinline` hints.
- `tools/go.mod` is the single linter-version source (v2.14.0); module and checksum files are
  LF; the release tag reaches the shell only through `env` after validation.
- New template fields of the 2026-12 game data are carried by the entity, the model and the
  mapper, but are neither generated nor editable. `ContentPool` stays a free-form map.

Snap and input (2026-12-23):

- Snap tie rule: the smaller move wins; of equal moves the lower guide line; on one line
  reached from two snap points of the dragged zone, the order leading edge, centre, trailing
  edge. A zone guide within 9 px wins over a grid line within 4 px. The result must not depend
  on map iteration order.
- No `Vec3` in the snap, no guide slice, no per-axis `snapAxis`. The dialog stores the last
  `ZoneEditorSnapResult` in one field.
- The Gio pin stays until a tagged Gio release contains upstream `c170b581`. No regression
  test for that bug: the owner declined one.

## 4. File modifications

**Since the snap rework was committed, uncommitted, nothing staged:**

- [owner_findings.md](backlog/owner_findings.md): the tournament entry trimmed to what is left
  (new tournament topologies and the provider rework; the two-player lock and the removal of
  the old variants are done), and a new entry for the Fractal connection order (§2).
- `.agent/backlog/review-gpt-6-astra-09-07.md`: deleted by the owner.
- This file: rewritten for the new job.

No Go file, test, golden or data file was touched.

**Gitignored `.agent/memories/` (the owner's machine only):** notes updated for the snap
rework, the Gio defect and the Fractal correction; `tools/` gained `mutate.ps1` (one textual
mutation, run the tests, restore the file) next to `gate.ps1`, `coverage-summary.ps1`,
`manifest/` and `dragprobe/`. No scratch folder is left.

## 5. Tests added or updated

**Since the snap rework: none.** The snap rework itself added 25 exact unit cases for
`SnapPosition`, tests for `Vec2.Round` and `IsIntegerType`, two dialog state tests, a
rendered-pixel test of the guide overlay and a benchmark; all committed in `6e4ef417`.

**Last full run (2026-12-23, Windows/amd64, Go 1.27.5, `GOAMD64=v1`, golangci-lint 2.14.0, on
the tree later committed as `6e4ef417`), all green:** `go build ./...`, `go vet ./...`; the
unit suite with coverage, **6316 / 8618 statements in 72 packages (73.2885%)**;
`go test ./test/... -count=1`; the integration suite; the GUI suite with no `.failure` file;
the test-layout check; `golangci-lint run ./...` with 0 issues; `wire diff` clean; `gofmt -l`
empty; `go mod tidy -diff` exit 0 in both modules. The owner reports the pull-request
pipeline green after his commits.

Native Linux, Steam Deck and the race detector are unavailable on this machine; no in-game
result is claimed.

## 6. Git status snapshot

Branch **`AD/vector_arithmetics`**, HEAD **`38a081fc`** ("cleanup"), level with
`origin/AD/vector_arithmetics`, then `6e4ef417` ("zone editor snapping"), `3135ea49` (the Gio
pin), `10e5f0a7` (Batch P), `c80b254d`, `6cc3352c`, `2f10f647`, then `84cf91e6`, which is
`master`. The owner is about to merge the branch to `master`.

`git status --short --untracked-files=all`:

```
 M .agent/backlog/owner_findings.md
 D .agent/backlog/review-gpt-6-astra-09-07.md
 M .agent/session-carry-forward.md
```

**Nothing staged.** The assistant performed no Git mutation. **The owner edits the tree while
the assistant works:** check `git status` and the file before assuming a file is as the
assistant left it, and never revert a change the assistant did not make.

## 7. Rejections / things the user declined

Do not re-propose any of these.

- **Snap rework (2026-12-23):** a `Vec3` for the offsets, with or without an alias or a new
  method; keeping `snapAxis` per axis (over extracted arrays or with an axis selector); a
  guide slice, `models.Positions` included (the owner took the zero-allocation walk of the
  map); a bit-identical contract; leaving or deferring the map-order tie; keeping
  `ZoneEditorSnapResult` as it was; mirroring the result into separate dialog fields; a
  scratch-only benchmark or a separate benchmark file; checking the drawn guide lines by eye
  instead of by a rendered-pixel test.
- **Gio mouse-drag fix (2026-12-23):** a regression test of any kind, the real-input one
  included (the owner: "it was not caused by this project logic - it was purely a library bug
  on a very specific environment"); staying on `v0.10.3` with a process-wide DPI override in a
  Windows-only file; going back to `v0.10.2`; pinning Gio `main`; a second probe run after the
  pin (the owner checked the drag himself).
- **Batch P:** a numerical tolerance anywhere (so `elenInv` in `nudgeZonesOffEdge` stays);
  keeping the scalar code at the four NaN-sensitive sites (the owner took the vector form with
  the stated contract); a scratch-only benchmark for the asset loop (the owner had the zone
  cases committed); gating on the `Random*` layout benchmark cases (they are informational).
  The owner approved the plan as a whole, the extra sites A14 (`FindOpenPosition`), A15
  (`DrawBackground` ratio) and B14 (hexagon-cap vertices) included.
- **Batch O:** a sibling `internal/services/zone_service_interfaces` package (the owner chose
  nested); renaming `utils`; keeping the import alias; a gopls rename or file-by-file manual
  edits; a value receiver; touching the driver's `getNeutralContentRows`; a commit per phase;
  recording missing test files instead of writing them. A repository-wide
  `golangci-lint --fix` was allowed but not used: explicit files only.
- **Template entity update:** a load-time rewrite of `receiverFilter: "starting_hero"` in old
  saves (offered, not requested); bumping `GeneratorOutputVersion` when no output changed;
  typing `ContentPool` before the exposure work.
- **GameData:** keeping encounter templates, biome decoration or campaign data. Deleting under
  `data/GameData` was a one-off permission; editing there is never allowed. Approval to edit
  the template entity or the registry is per request and does not carry over.
- **Batch N:** a new selector enum; `(rows, ok)` results; Cancel/Apply on the content dialog;
  sections that each call `UpdateState`; integration-only panel round trips; `//go:noinline`.
- **Batch M:** compact (non-indented) JSON output; overrides against a retained base; a
  raw-JSON override map; persisting the pending-conversion baseline.
- **Batch K:** keeping retired topology constants; auto-fixing unknown IDs; a silent
  descriptor or creator fallback.
- **Batch J:** a `dtos` alias or `ContentRuleKey` in `internal/common`; moving the
  `contentRuleHandler` catalogue into `content_rules` (recorded, not assigned).
- **Batch H:** local test scripts for the release workflow in the repository; any WSL use;
  hard-coding the linter version in two places.
- **Batch G and F:** an automated Gio allocation threshold; restoring the editor legend;
  per-renderer curve math; a display-only connection type change (leaving Portal clears the
  rules).
- **Earlier, still in force:** do not reopen Batch C or E decisions (arena recomputation,
  remembered player counts, persisted guard preset identity, the Plastic/Bronze tables,
  `GeneratorConfig` player rejection); `ReadCurrentState(func(*dto))` or any live state
  pointer for panels; persisting the output directory in any form.
- **Never** run a blanket GUI `-update` (it once rewrote about 280 unrelated goldens); accept
  only the `.failure` files a plain run produces, each explained. Never claim an unobserved
  engine outcome.

## 8. Open questions and confirmed later scope

**To ask the owner before the investigation plan is written (AGENTS.md §3.1).** None of these
is decided.

- **Depth.** He said the entire project. Confirm that this includes the editor tools and the
  analysis features, not only generation and template values, and how deep the summary should
  go on things this project will plainly never take (auto-update, donation links, WPF theming).
- **Other sources.** Whether the original project by KhanDevelopsGames, the comm9896 fork and
  OldenEraMaps (named in his backlog for the Validation tab) belong in the same investigation
  or stay out.
- **Running it.** Whether AuroraRMG may be built and its tests run (the SDK is installed; a
  build writes `bin/` and `obj/` inside its checkout), or whether the work is reading only.
  Whether to generate templates with it for comparison.
- **The ready maps.** Whether the 53 templates in `ReadyMaps/` should be mined for values
  (ranges, SIDs, fields this project never emits) and compared with this project's registry
  and example templates.
- **Game version.** Which game version this project's data stands for, against AuroraRMG's
  0.82.10, and whether a difference in values is a finding or expected.
- **What counts as a difference.** Every implementation difference, or only those that show
  in the exported template or in what the user can do.
- **The documents.** File names and place (proposal: `.agent/backlog/aurora-rmg-summary.md`
  and `.agent/backlog/aurora-rmg-backlog.md`), language (English assumed), and whether the
  summary is one file or one per area.
- **Selection.** How he wants to pick: a checklist in the summary, a table with value and
  effort estimates, or a question round per area.
- **The backlog.** Whether it follows the deleted review's format exactly (severity, stable
  numbers, evidence, fix, owner decision, verification, batch table), and whether the open
  entries of `owner_findings.md` are folded into it or stay separate.
- **Credit.** Whether adopted ideas should be credited to AuroraRMG in this project's README.
- **Sessions.** Whether to stop after the summary document for his selection, which is the
  natural break, or to push on to the backlog in the same session if context allows.

**In-game validation queue (was §10 of the review; needs the game or a reproducer from the
owner):**

1. Bonuses and bans: whether the exported SIDs take effect in game.
2. Hero-hire ban: the generator emits it only for Single Hero mode; whether FinalBattle and
   Lost Start Hero must ban hiring too.
3. A current saved state plus PNG showing a missing solid parallel edge.
4. The Geometric Hub schema-v1 artifact: old saves lack the positions and cannot be migrated;
   recreate and re-save under current code and compare.
5. Historical preview artifacts: an exact new reproducer if any remain.

**Owner backlog ([owner_findings.md](backlog/owner_findings.md)), not scheduled:** an OCR tool
for golden versus failure images; new tournament-specific topologies; zone-content presets
(deferred, uninvestigated); the template-model follow-ups (mapper precalculating `Quality`,
removing the template converters, moving `templateRevision` to the model); a Validation tab;
exposing the new template fields in the generator and GUI; the Fractal connection order. The
AuroraRMG job is expected to feed several of these.

**Recorded for the owner, not assigned:**

- Old `.gen.json` saves still hold `receiverFilter: "starting_hero"`; nothing rewrites them.
- `extra_poor_buildings_construction` is used by an example template and defined nowhere.
- `getTournamentRules_test.go` and `getGladiatorArenaRules_test.go` point the configuration
  at the `expected` value itself, so an implementation that overwrote it would still pass.
- Files other than `castleFactory.go` and `generatorConfig.go` were not audited for public
  methods without a dedicated test file.
- This checkout holds some LF-committed files with CRLF endings (the generator hash fixture,
  files under `data/`). Git reports no change; byte-level tools do.
- `SaveState` and `UpdateTemplate` do not validate (programmatic bypass, no GUI path).
- The test folder `common_topologies/topologies/` does not mirror `topologyDescriptors.go`.
- No unit test covers the castle branch of `reapplyManualEdits`.
- AGENTS.md §4.4.1 rule 4 places Model/Entity conversion in `internal/repositories`; the
  template and editor-state mapping actually runs in `file_service.FileService`.
- `contentRuleHandler` holds the content-rule catalogue and describe logic (business logic in
  a handler).
- The zone editor toolbar's "Delete selected" state is one frame late after a canvas
  selection; curves are built twice per editor rebuild; a service comment still names the
  legacy rebuild entry point.
- The editor's connection-type dropdown can turn an unlisted stored type (for example
  Proximity) into Direct on selection; road policy still stamps correctly.
- `ConnectionLegendRow` is exported but used only by `LegendRows`.
- The content dialog regroups rows on open; `NewLayoutPanel` stores a `previewHandler` it
  never reads.
- Random topology reapply takes `orientation` from the fresh generation.

**Recorded during Batch P, not assigned:**

- Fractal with 8 players and 1 neutral zone: now in the owner's backlog, with the corrected
  description (only the order of two connections varies; see §2).
- The timing gate of this machine cannot resolve less than a few percent. If the owner wants
  certainty about the per-pixel loop, rerun the raster benchmark on a quiet desktop.
- `Vec2FromPolar` is a plain function and does not inline (two trigonometric calls). All its
  callers run once per zone.

**Recorded during the Gio pin, not assigned:**

- The GUI suite cannot see a platform input defect: it never enters Gio's OS backend, and its
  drags are touch-sourced. This is a property of the harness, not a gap to close without the
  owner asking.
- The pin is to an untagged upstream commit. Dependabot will offer the next Gio tag; it is
  expected to contain the fix, which has to be checked rather than assumed.
- Linux was not built or run with the pinned Gio on this machine.

**Recorded during the snap rework, not assigned:**

- With snap on, an axis is left free only above a zone radius of 56 px. Whether a dragged
  zone should be able to rest between grid lines at normal sizes is a design question nobody
  asked; the behaviour is as it was.
- `Vec2.Round` is not inlined at its call site in `nearestGridLine` (three calls per snap).
  The snap is faster than before all the same.
- CI lints without build tags, so files tagged `integration_test` or `gui` are never linted.
  With the tags on they show 114 findings in the GUI test package and the dialog and editor
  test exports, nearly all `funcorder` and `godot`. Nothing new was added to them.
- One mutation batch reported a broken build 18 times in a row and was clean when repeated;
  the cause was not found.
- `coverage.html` in the repository root is a stale, ignored artifact that still shows the old
  snap code.

## 9. Next recommended actions

1. **Owner:** commit the three changed files (or discard the handoff rewrite if he prefers his
   own wording) and merge `AD/vector_arithmetics` to `master`. The assistant never stages,
   commits, creates or switches branches.
2. **Next session, first:** read this file, look at `..\AuroraRMG` (confirm the revision is
   still `5a38ae8` or note the new one), and ask the questions of §8. Do not start reading
   45,000 lines before the scope is agreed.
3. **Then:** write the investigation plan under `.agent/plans/`, have it reviewed on
   `gpt-6.3-astra`, get the owner's approval, and investigate area by area (§3). Keep working
   notes under the gitignored `.agent/memories/aurora/` and delete them when the documents
   are committed.
4. **Deliver** the summary document, stop for the owner's selection, then write the backlog
   document in batches. No code change in this project belongs to that session.

## 10. Carry-forward prompt

> Read [AGENTS.md](../AGENTS.md) first, then [this handoff](session-carry-forward.md). It is
> self-contained.
>
> **The previous work is closed:** Batches A–P, the Gio pin and the zone editor snap rework are
> committed (`10e5f0a7`, `3135ea49`, `6e4ef417`) and the review document that drove them is
> deleted because nothing is left in it. Check `git status` and `git log` first. Never revisit
> or "improve" committed work.
>
> **The job now: investigate AuroraRMG**, a fan fork of the project that inspired this one,
> checked out at `..\AuroraRMG` (C#, WPF, about 45,000 lines, MIT). The owner wants, in this
> order: (1) an investigation of the whole project and a full summary document of it, covering
> its functionality, game template values, generation features and implementation differences
> against this project; (2) to pick from that himself; (3) a backlog markdown file for this
> project, detailed and in batches, shaped like the deleted review. §3 of the handoff holds
> what is already known about the checkout and a proposed method; §8 holds the questions to
> ask him first. Follow AGENTS.md §3.1: questions, scope read back, a plan under
> `.agent/plans/`, independent review, owner approval, and only then the investigation. No
> code in this project changes in that session.
>
> **For that job:** `..\AuroraRMG` is read-only; every claim about it carries a file, a line
> and its revision, and anything taken from its README without checking the source says so;
> nothing can be verified in game; values and fields for `data/`, the template schema and the
> registry are proposed, never applied; the output directory rule is not up for comparison.
>
> **The owner edits the working tree while you work.** Before assuming a file is as you left
> it, look at `git status` and the file. Never revert a change you did not make.
>
> **Baseline:** every suite green, lint 0, `wire diff` clean, coverage **6316 / 8618
> statements (73.2885%)**, 2302 uncovered, measured on the tree committed as `6e4ef417`.
> Compare exact fractions and the uncovered count.
>
> **Hard rules (AGENTS.md §2), one line each:** never modify `data/`, the template schema or
> the registry without the owner's explicit approval for that request; keep Windows and Linux
> working; test every non-trivial change and check coverage before and after; plans are
> durable files under `.agent/plans/`; never stage, unstage, commit, push, stash, switch
> branches or touch worktrees; never bulk-rewrite; never change or persist the
> machine-detected output directory.
>
> **Also binding:** §3 "Settled behavior" and §7 of the handoff. Never enable the
> `integration_test`, `gui` or `wireinject` tags globally; never hand-edit generated Wire;
> never add a seam to production code for a unit test.
>
> **Traps:**
>
> - PowerShell 5.1 drops embedded double quotes passed to native commands: use the search tool
>   or `Select-String`. Quote flags such as `'-bench=.'` and `'-tags=integration_test,gui'`.
>   `R` is an alias of `Invoke-History`: never name a helper function `R`.
> - Never round-trip a `.go` or UTF-8 file through `Get-Content` / `Set-Content`; use the edit
>   tools or `[System.IO.File]` with UTF-8 without BOM. A here-string drops its final newline:
>   run `gofmt -l` on new and appended files.
> - Tool calls issued in one batch do not see each other's results: an edit and a build in the
>   same batch means the build ran on the old file.
> - "0 issues." next to a typecheck error is not clean: check `$LASTEXITCODE`. Lint every new
>   file before calling a phase done (`godoclint` wants `[math.Atan2]` in doc comments,
>   `golines` rejects long recorded-hash lines; wrap by hand in the house shape).
> - Ignore the exit code of `wire gen`; trust `wire diff`.
> - Coverage profiles repeat blocks per test binary: dedupe by file and range keeping the
>   maximum count. A refactor that folds statements shrinks both numbers of the fraction.
> - Unstaged moves are invisible to plain `git diff`; `git mv` stages, so move with
>   `Move-Item`.
> - Timing benchmarks on this laptop cannot resolve a few percent. Compile each state once,
>   pin to the performance cores, interleave rounds, and gate on allocs/op, B/op and
>   instruction counts.
> - For an old-against-new proof without touching Git state: `git archive` HEAD into gitignored
>   scratch, lay the current tests over it, run them there.
> - Never keep a blanket GUI `-update`. Go 1.27 promoted-field literals stay flat.
> - No Python on this machine (Node 22 is available). The owner's `air` watcher can wipe
>   `tmp/`: keep scratch under the gitignored `.agent/memories/<topic>/` and delete it when the
>   batch is committed. If `.agent/memories/` exists on this machine, read its notes and reuse
>   `tools/` (coverage summary, gate, manifest); if it does not, nothing in this handoff
>   depends on it.
> - Native Linux, Steam Deck and the race detector are unavailable here. Claim no in-game
>   result.
> - Two frames of one unchanged GUI state differ by up to 7 levels per channel on this GPU: a
>   rendered-pixel comparison needs a tolerance, and its reference point must not come from
>   the pixels under test.
> - A wrong tie rule in map-walking code shows only for one iteration order: test it over many
>   calls and both insertion orders, and mutate to prove the test can fail.
> - CI lints without build tags; lint tagged files yourself with
>   `--build-tags=integration_test,gui` and compare the count with HEAD.
> - The GUI suite injects events into an auxiliary router and never enters Gio's OS backend: a
>   green GUI run says nothing about real mouse or touch input. Anything that moves the real
>   mouse (the local drag probe) needs the owner's consent each time.
