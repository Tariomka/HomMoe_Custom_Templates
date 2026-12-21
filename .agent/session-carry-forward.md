# Carry-forward: Batches A–O are CLOSED; Batch P (review §4.1, Vec2 audit) is next

Date: 2026-12-21.

Nothing is in progress. Batch O is owner-reviewed and committed (`36d5854`, "Phases complete")
on `AD/service_renaming_work`, which is in sync with its origin branch and two commits ahead of
`master` (`d188aa9`). After that commit the owner asked for a documentation cleanup, which is
the only uncommitted work (documents only, nothing staged).

Durable records, in order of authority: [AGENTS.md](../AGENTS.md), the
[review](backlog/review-gpt-6-astra-09-07.md) (one self-contained section per finding, one row
per batch in §9, the owner validation queue in §10),
[owner_findings.md](backlog/owner_findings.md) (the owner's open backlog) and
[test_observations.md](backlog/test_observations.md). Finished plans and reports are deleted
once their work lands; this file carries what a new session needs and nothing else.

## 1. Session goal

**This session (2026-12-21, complete):** Batch O (review §2.8 and §2.10) from the question
round to the owner's commit, then the `.agent` cleanup the owner asked for.

**Next session:** Batch P (review §4.1, owner request O20): audit production `data.Vec2`
usage and replace handwritten vector arithmetic with equivalent `Vec2` operations. Nothing is
inventoried, asked or planned yet. Start at §9.

## 2. Fixes applied

Batch O fixed no bug; it was two behaviour-preserving changes. Two corrections came with it:

- [topologyConnectionService.go](../internal/services/template_generator/providers/topology/base/topologyConnectionService.go):
  the longer package qualifier pushed `NewTopologyConnectionService` past 120 columns; the
  signature is wrapped in the house shape.
- [review](backlog/review-gpt-6-astra-09-07.md): the foothold-road link of §1.10 pointed at
  stale lines; it now points at `roadFactory.go#L78-L85` in the renamed package.

The cleanup turned every link that pointed at a deleted plan or report into plain text (nine
in the review, one of them dead since Batch K).

## 3. Features added / changed

### Batch O (committed in `36d5854`)

- **§2.8.** The zone services live in
  [internal/services/zone_services](../internal/services/zone_services); their contracts are
  nested in `zone_services/zone_service_interfaces`; `utils` kept its name. Importers use no
  alias. Mirrored tests: `test/unit/internal/services/zone_services/`.
- **§2.10.** [GeneratorConfig.GetNeutralMandatoryContent](../internal/models/config/generatorConfig.go)
  replaces the provider's private lookup. It lends the configured rows (Highest is the Hub
  rows, an unknown or out-of-range quality is nil); callers clone before changing anything.
- Seven dedicated test files for public methods of `castleFactory.go` and `generatorConfig.go`
  that had none, plus one for the new lookup.
- No behaviour, output, golden, hash or allow-list changed. Coverage stayed at exactly
  6312 / 8628 statements.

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
  PNG. No per-renderer curve math. **Batch P must respect this.**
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

## 4. File modifications

**Batch O (committed in `36d5854`):** 55 files moved (`internal/services/zones/**` and
`test/unit/internal/services/zones/**` to their `zone_services` paths), 62 Go files edited in
place (importers, the regenerated `wire_gen.go`, three mock comments, `generatorConfig.go`),
8 test files created, and `AGENTS.md`, `README.md` and the three backlog documents updated.

**Cleanup (uncommitted):**

- Deleted: `.agent/plans/batch-m-persistence-format.md`,
  `.agent/plans/batch-n-panel-state-organization.md`,
  `.agent/plans/batch-o-naming-and-lookup.md`,
  `.agent/investigations/batch-l-compact-state.md` (both folders are now gone; AGENTS.md §4.8
  recreates `.agent/plans/` with the next plan). All four remain in Git up to `36d5854`.
- Edited: [review](backlog/review-gpt-6-astra-09-07.md) (one current progress paragraph
  instead of five, links to deleted documents turned into plain text, Batch O recorded as
  committed), [owner_findings.md](backlog/owner_findings.md) (nine delivered entries removed),
  this file (rewritten, about 2,100 lines down to under 400).
- Gitignored `.agent/memories/`: 747 MB of per-batch scratch deleted. What stays is the
  eight note files, `tools/` (`coverage-summary.ps1`, `gate.ps1`, `manifest/`) and
  `template-schema/` (`new-template-fields.md` with its two checker programs).

## 5. Tests added or updated

**Batch O:** `getNeutralMandatoryContent_test.go`, `isTournamentMode_test.go`,
`isCityHoldMode_test.go`, `isSingleHeroMode_test.go`, `getHeroSettings_test.go`,
`getGameEndConditions_test.go` (under `test/unit/internal/models/config/generatorConfig/`),
`createPlayerSpawnCastle_test.go` and `createAbandonedOutposts_test.go` (under
`test/unit/internal/services/zone_services/castleFactory/`). The 39 mirrored zone tests moved
with the package.

**Last full run (2026-12-21, Windows/amd64, Go 1.27.5, golangci-lint 2.14.0, on the tree that
became `36d5854`), all green:**

- `go build ./...`, `go vet ./...`: exit 0.
- `go test ./test/unit/... -count=1` with coverage: exit 0, **6312 / 8628 statements in 72
  packages (73.1572%)**. Without the three panel packages: 6084 / 8123 (74.8984%).
- `go test ./test/... -count=1`: exit 0.
- `go test -tags=integration_test ./test/integration/... -count=1`: exit 0.
- `go test -tags='integration_test,gui' ./test/integration/gui/... -count=1`: exit 0, no
  `.failure` file.
- `go run ./cmd/testlayoutcheck .`: passed. `golangci-lint run ./...`: 0 issues.
  `wire diff ./internal/composition/...`: clean. `gofmt -l`: empty. `go mod tidy -diff`:
  exit 0 in both modules.

The cleanup touched no Go file, so nothing was rerun. Native Linux, Steam Deck and the race
detector are unavailable on this machine; no in-game result is claimed.

## 6. Git status snapshot

Branch **`AD/service_renaming_work`**, HEAD **`36d5854`** ("Phases complete"), then `c4f41cd`
("docs"), then `d188aa9` ("Panel state organization (#57)") which is `master` and
`origin/master`. The branch equals `origin/AD/service_renaming_work` and is two commits ahead
of `master`; whether a pull request exists was not checked.

`git status --short --untracked-files=all` at the end of the session, all from the cleanup:

```
 M .agent/backlog/owner_findings.md
 M .agent/backlog/review-gpt-6-astra-09-07.md
 M .agent/session-carry-forward.md
 D .agent/investigations/batch-l-compact-state.md
 D .agent/plans/batch-m-persistence-format.md
 D .agent/plans/batch-n-panel-state-organization.md
 D .agent/plans/batch-o-naming-and-lookup.md
```

Nothing staged. The assistant performed no Git mutation.

## 7. Rejections / things the user declined

Do not re-propose any of these.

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

**Review items still open:** §4.1 only (Batch P).

**Owner validation queue (review §10, needs the game):** bonuses and bans taking effect
in-game; hero-hire ban policy for FinalBattle and Lost Start Hero (source emits it only for
Single Hero); a current reproducer for a missing solid parallel edge in the PNG; the Geometric
Hub v1 artifact; historical preview artifacts.

**Owner backlog ([owner_findings.md](backlog/owner_findings.md)), not scheduled:** an OCR tool
for golden versus failure images; new tournament-specific topologies; zone-content presets
(deferred, uninvestigated); the template-model follow-ups (mapper precalculating `Quality`,
removing the template converters, moving `templateRevision` to the model); a Validation tab
after studying two external repositories; exposing the new template fields in the generator
and GUI (notes for that work, local only: `.agent/memories/template-schema/new-template-fields.md`).

**Recorded for the owner, not assigned:**

- Old `.gen.json` saves still hold `receiverFilter: "starting_hero"`; nothing rewrites them.
- `extra_poor_buildings_construction` is used by an example template and defined nowhere.
- `getTournamentRules_test.go` and `getGladiatorArenaRules_test.go` point the configuration
  at the `expected` value itself, so an implementation that overwrote it would still pass.
- Files other than `castleFactory.go` and `generatorConfig.go` were not audited for public
  methods without a dedicated test file. Seen while preparing Batch P: `Vec2.Distance` and
  `Vec2.RotateClockwise` have none.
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
- The review still holds four links to source files that later batches removed
  (`manualZoneSave.go` twice, `getManualZones_test.go`, `webTopology.go`). They are evidence
  of the reviewed revision inside fixed findings and were left as they are.

## 9. Next recommended actions

1. **Owner:** review and commit the cleanup; merge `AD/service_renaming_work`; create the
   Batch P branch. The assistant never stages, commits, creates or switches branches.
2. **Batch P, in AGENTS.md §3.1 order:** inventory, ask every open question, read the scope
   back, write the plan to `.agent/plans/batch-p-<name>.md` (AGENTS.md §4.8), independent plan
   review, owner approval, baseline, implement, final gate, implementation review, documents,
   handoff. **No Go edit before the owner approves the plan.**
3. Afterwards: the owner's backlog (§8).

**Batch P starting point** (read [review §4.1](backlog/review-gpt-6-astra-09-07.md) first; it
holds the approved scope and the verification list):

- Scope: audit non-protected production `data.Vec2` usage; replace arithmetic only where an
  existing operation is equivalent and clearer; record justified exclusions; add a method
  only for concrete callers, with its own tests. The owner's own examples are `positionAngle`
  and `FindOpenPosition`. No bulk rewrite, no protected tree, no generated code.
- Quick count on `36d5854`, **not** a plan inventory: 28 production files outside
  `internal/registry` and `internal/entities` name `data.Vec2` (68 occurrences), most in
  `internal/helpers/geometry_helpers` (15), `internal/services/preview_service` (14),
  `internal/models/preview` (9) and `internal/services/asset_provider` (7). About 16
  production files do scalar `.X` / `.Y` arithmetic.
- [vec2.go](../internal/helpers/data/vec2.go) is generic (`Vec2[T INumeric]`) and offers
  `Add`, `Subtract`, `MultiplyComponent`, `MultiplyScalar`, `DivideComponent`,
  `DivideScalar`, `SquaredLength`, `DotProduct`, `CrossProduct`, `Distance`,
  `RotateClockwise`, `Transform`, `ToPoint`, `ToPointRounded`, `NewVec2`, `Vec2FromPoint`.
- Questions to open with (add what the inventory raises): which packages are in scope (is
  `app/gui` included); is the bar bit-identical results, or is a stated tolerance acceptable
  anywhere; which new methods, if any, and their names; whether the shared curve builder and
  the PNG rasterizer are in or out; which benchmarks decide "no slower" (generation,
  `BenchmarkEditorWindow_TabCycling`, preview); plan shape and commit points; review model
  (Batch N and O used GPT-6.3 Astra, AGENTS.md §3.4 names GPT-6.1 Sol).
- Guards: no generator hash and no GUI golden may move (that is the proof of numerical
  equivalence); the layering allow-lists; floating-point operation order where rounding
  matters; zero-length and degenerate inputs; no new allocation on hot paths.
- Baseline to beat: every suite green, lint 0, coverage **6312 / 8628**. Rerun it on the new
  branch before the first edit.

## 10. Carry-forward prompt

> Read [AGENTS.md](../AGENTS.md) first, then [this handoff](session-carry-forward.md). It is
> self-contained.
>
> **Batches A–O are CLOSED.** Batch O (zone services renamed to
> `internal/services/zone_services` with nested `zone_service_interfaces`, and the neutral
> content lookup moved to `GeneratorConfig.GetNeutralMandatoryContent`) is committed as
> `36d5854`. Never revisit or "improve" a closed batch.
>
> **Start Batch P:** review §4.1 (owner request O20), the `data.Vec2` audit: replace
> handwritten vector arithmetic with equivalent `Vec2` operations in permitted production
> code, behaviour and numbers preserved. Nothing is planned yet. Follow AGENTS.md §3.1:
> inventory, ask every open question, summarize, plan in `.agent/plans/`, independent review,
> owner approval, baseline, and only then edit Go. §9 of the handoff holds the starting point,
> the opening questions and the guards.
>
> **Baseline:** every suite green, lint 0, `wire diff` clean, coverage **6312 / 8628
> statements (73.1572%)**, which is the floor. Compare exact fractions.
>
> **State:** check `git status` first. At the end of the last session the branch was
> `AD/service_renaming_work` at `36d5854` with an uncommitted documentation cleanup (three
> modified and four deleted files under `.agent`), nothing staged. The owner creates the
> Batch P branch. Preserve the owner's state exactly.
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
> - PowerShell 5.1 drops embedded double quotes passed to native commands, so a quoted
>   `git grep` pattern silently searches for something else: use the search tool or
>   `Select-String`. Quote flags such as `'-bench=.'` and `'-tags=integration_test,gui'`.
> - Never round-trip a `.go` or UTF-8 file through `Get-Content` / `Set-Content`; use the edit
>   tools or `[System.IO.File]` with UTF-8 without BOM. Run `gofmt -l` on new files.
> - "0 issues." next to a typecheck error is not clean: check `$LASTEXITCODE`, and clear the
>   linter cache before believing an unexpected finding. A Go toolchain bump shifts the
>   coverage denominator.
> - The formatter wraps long signatures in a shape this codebase does not use: format
>   explicit files (`golangci-lint fmt <file>`) and restore the house shape by hand.
>   `funcorder` wants private test helpers below the tests.
> - Ignore the exit code of `wire gen`; trust `wire diff` and the diff of `wire_gen.go`.
> - Coverage profiles repeat blocks per test binary: dedupe by file and range keeping the
>   maximum count.
> - Unstaged moves are invisible to plain `git diff`: use
>   `git status --short --untracked-files=all`, content-hash manifests per checkpoint and
>   `git diff --no-index` against an export of HEAD. `git mv` stages, so move with
>   `Move-Item`.
> - Never keep a blanket GUI `-update`. Go 1.27 promoted-field literals stay flat.
> - No Python on this machine (Node 22 is available). The owner's `air` watcher can wipe
>   `tmp/`: keep scratch under the gitignored `.agent/memories/<topic>/` and delete it when
>   the batch is committed. If `.agent/memories/` exists on this machine, read its notes and
>   reuse `tools/` (coverage summary, gate, manifest); if it does not, nothing in this handoff
>   depends on it.
> - Native Linux, Steam Deck and the race detector are unavailable here. Claim no in-game
>   result.
