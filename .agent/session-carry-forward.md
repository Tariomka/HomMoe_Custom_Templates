# Carry-forward: Batches A–O are CLOSED; Batch P is implemented and awaits the owner's commit

Date: 2026-12-22.

Batch P (review §4.1, owner request O20, the `data.Vec2` audit) is implemented, verified and
independently reviewed. It sits **uncommitted** in the working tree of `AD/vector_arithmetics`
(HEAD `c80b254d`), nothing staged. The owner reviews and commits. After that the review has no
open item left.

Durable records, in order of authority: [AGENTS.md](../AGENTS.md), the
[review](backlog/review-gpt-6-astra-09-07.md) (one self-contained section per finding, one row
per batch in §9, the owner validation queue in §10),
[owner_findings.md](backlog/owner_findings.md) (the owner's open backlog) and
[test_observations.md](backlog/test_observations.md). The Batch P plan
(`.agent/plans/batch-p-vec2-audit.md`, untracked) stays until the owner has committed; every
decision it holds is repeated here and in review §4.1.

## 1. Session goal

**This session (2026-12-22, complete):** Batch P from the inventory to the final gate: replace
handwritten vector arithmetic in permitted production code with `data.Vec2` operations,
behaviour and numbers preserved.

**Next session:** whatever the owner's review of Batch P raises, then the owner's separate
request for this branch: a readability rework of
[zoneEditorGeometryService.go](../internal/services/connection_editor/zoneEditorGeometryService.go)
(§9). **Remind the owner of that request first.**

## 2. Fixes applied

Batch P fixed no bug; it is a behaviour-preserving refactor. Two things were corrected on the
way:

- The plan's first benchmark procedure reported regressions between identical binaries. It was
  replaced by pinned, interleaved rounds with allocation and instruction-count gates (§3).
- The first implementation review found one new test that could not fail and six that did not
  reach the line they were meant to guard. All were rewritten and each was shown to fail under
  a temporary mutation of that line.

## 3. Features added / changed

### Batch P (uncommitted)

- **New in [vec2.go](../internal/helpers/data/vec2.go):** `Angle()` (`math.Atan2(Y, X)`),
  `Vec2FromPolar(angle, radius)`, `Min(other)`, `Max(other)` (builtin `min` / `max` per
  component), `Clamp(lowest, highest)` (scalar bounds), `ChebyshevLength()`.
- **39 call sites in 22 production files** use vector operations now. Existing methods:
  `CalculatePointTowards`, the zone-drag dead zone, the dashed-line segment length, the scatter
  nudge normal (`RotateClockwise`), `nearestIndexInRange`, the asset fitter,
  `ensureManualPositions`, the Delaunay orientation and span, `fitToCanvas`, the balanced
  cluster `createPositions`, the per-pixel sampling in `drawAsset` and
  `calculateBilinearInterpolation`, the background size ratio, the edge label point
  (`GetVectorOnQuadraticBezierCurve` at 0.5), the `FindOpenPosition` grid candidate. New
  methods: `positionAngle`, `sortTiersByAngle`, every polar placement (`circlePoint`,
  `buildPetal`, hub interiors, ring / hub / spoke / balanced-ring points,
  `CreatePositionsFromPlans`), `GetPositionBounds`, `getMinMaxPositions`, the drag and add-zone
  clamp, `drawLine`, the hexagon-cap vertices. `canvasMetrics` holds one `center` vector; its
  `center()` method and `cx` / `cy` are gone.
- **Equivalence contract (owner-accepted):** bit-identical for every input that produces no
  NaN in the old code, on `windows/amd64` and `linux/amd64` at the default `GOAMD64=v1`.
  Outside it, measured and shown to the owner:
  - a NaN input changes a value in `getMinMaxPositions` (the old comparisons skipped it) and
    in the asset-fitter deviation (`math.Max(+Inf, NaN)` is `+Inf`, builtin `max` gives NaN);
    elsewhere only the payload bits of the NaN differ;
  - `+0` meeting `-0` in `getMinMaxPositions` now returns `-0` (same canvas coordinate for a
    positive side);
  - with `GOAMD64=v3` or on arm64 the compiler may fuse multiply-add differently once a product
    sits behind `Vec2FromPolar`. Not built, not shipped, nothing claimed.
- **Left as they are, with reasons:** the shared curve builder (already vectorised);
  `Vec2[int]` as an index pair; `SnapPosition`, `snapAxis`, `otherZoneGuides` (the owner's
  separate rework); `squarePerimeterPoint`, `evenChainCircumradius`, the Delaunay determinant;
  the three super-triangle points (a vector form would turn `-0` into `+0`); width and height
  in `drawAsset`; `elenInv` in `nudgeZonesOffEdge` (needs a tolerance, declined);
  `image.Point`, `f32.Point` and layout-constraint math in `app/gui`.
- **Proof that no number changed:**
  - HEAD was exported with `git archive` and the current test tree laid over it: the whole unit
    suite and the new GUI cases pass on the old production code and on the new;
  - a snapshot of 189,817 lines of public output (preview layouts, generated positions, editor
    geometry, canvas hashes) is byte-identical between the old export and the working tree;
  - an old-against-new harness over 32 expressions (39 sites), 1 to 4 million inputs each,
    found no difference inside the contract;
  - no generator hash, golden or PNG expectation moved; `GeneratorOutputVersion` unchanged.
- **Performance:** allocs/op identical on every benchmark case. The fitted raster cases carry
  16 B/op more (the fitter closure captures the centre point; no extra allocation). Compiled
  size: `drawLine`, `drawDashedLine`, `nudgeZonesOffEdge` unchanged, `drawAsset` 217 to 224
  instructions, the bilinear sampler 173 to 177, `fitToCanvas` 206 to 214. Timing, eight
  interleaved rounds: median ratio 1.003 over 18 raster cases, 0.999 over 12 fixed scatter
  cases. **Limit:** this laptop cannot resolve less than a few percent (identical binaries
  differed by 10 to 20% on the generation benchmark).
- **Benchmark:** `BenchmarkPreviewGeneratorService_CreatePreviewImage` gained six cases with
  zone artwork (`ArenaRoaded_32`, `ZonesInterior_24`, `ZonesFitted_24`, `ZonesFittedShrunk_24`,
  `ZonesFittedEnlarged_24`, `ZonesFittedDirectRoaded_24_32`); before, it never reached
  `drawAsset`.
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
## 4. File modifications

All uncommitted, nothing staged. `git diff --shortstat HEAD`: production 22 files (+117 / -135),
tests 18 files (+964 / -4), plus 11 new files.

**Production (22, edited):**
`internal/helpers/data/vec2.go` (six operations), `internal/helpers/math.go`,
`internal/helpers/geometry_helpers/{delaunayTriangulation,positionBounds}.go`,
`internal/services/asset_provider/assetProvider.go`,
`internal/services/connection_editor/{zoneEditorGeometryService,zoneEditorService}.go`,
`internal/services/preview_service/{assetFitter,layoutBalancedRings,layoutGeometry,layoutRingHub,layoutScatter,previewGeneratorService}.go`,
`internal/services/template_generator/providers/topology/{geoHubGeometry,geometricHubLayout,geometricTopology,geometryHelpers}.go`,
`.../topology/position_layout/positionLayoutService.go`,
`.../topology/tournament_variant/balancedClusterService.go`,
`app/gui/dialogs/{zoneEditorCanvas,zoneEditorDialog,zoneEditorInteractionState}.go`.

**Test helpers (2, new):** `test/test_helpers/positionBits.go` (`PositionBits`,
`PositionBitsByName`, `PositionFingerprint`), `test/test_helpers/generatorPositions.go`.

**Tests (8 new, 18 edited):** see §5.

**Documents:** [review](backlog/review-gpt-6-astra-09-07.md) (§4.1 marked fixed with a
self-contained resolution, the Batch P row of §9, the progress paragraph),
[owner_findings.md](backlog/owner_findings.md) (the Vec2 entry removed), this file
(rewritten), `.agent/plans/batch-p-vec2-audit.md` (new, untracked).

**Gitignored `.agent/memories/`:** `tooling-and-shell.md` (coverage figures, benchmark method,
the old-tree technique), `settled-decisions.md` (Batch P), and the scratch folder `batch-p/`
(about 460 MB: old-tree export, snapshot and harness programs, benchmark binaries and
outputs). **Delete `batch-p/` once the owner has committed.**

## 5. Tests added or updated

**New files** under `test/unit/internal/helpers/data/vec2/`: `angle_test.go`,
`vec2FromPolar_test.go`, `min_test.go`, `max_test.go`, `clamp_test.go`,
`chebyshevLength_test.go`, and `distance_test.go`, `rotateClockwise_test.go` for the two
existing methods that had none.

**Extended** (exact assertions; a scalar formula as the oracle where one can be written out, a
recorded fingerprint of every coordinate bit or a canvas hash where it cannot):
`calculatePointTowards_test.go`, `getPositionBounds_test.go`,
`createDelaunayTriangulation_test.go`, `findOpenPosition_test.go`, `buildGeometry_test.go`,
`buildPreviewLayout_test.go` (ring, hub, multi-hub, balanced rings, scatter, fixed),
`createPreviewImage_test.go`, `drawPlayerZone_test.go`, `drawBackground_test.go`,
`assetProvider/common_test.go`, `createPositionsFromPlans_test.go`,
`createClusterVariant_test.go`, `squareTopology` (test and common), `geometricTopology`,
`geometricHubTopology`. GUI: four serial data assertions in
`test/integration/gui/zoneEditorPointer_integration_test.go`. Benchmark:
`test/performance/preview_raster_test.go`.

Float vectors are compared by bit pattern (`test_helpers.PositionBits`): plain equality treats
`+0` and `-0` as the same value.

**Last full run (2026-12-22, Windows/amd64, Go 1.27.5, `GOAMD64=v1`, golangci-lint 2.14.0, on
the final tree), all green:**

- `go build ./...`, `go vet ./...`: exit 0.
- `go test ./test/unit/... -count=1` with coverage: exit 0, **6309 / 8619 statements in 72
  packages (73.1987%)**, 2310 uncovered. Baseline before the batch: 6312 / 8628 (73.1572%),
  2316 uncovered.
- `go test ./test/... -count=1`, `go test -tags=integration_test ./test/integration/...
  -count=1`, `go test -tags='integration_test,gui' ./test/integration/gui/... -count=1`: exit
  0, no `.failure` file.
- `go run ./cmd/testlayoutcheck .`: passed. `golangci-lint run ./...`: 0 issues, exit 0.
  `wire diff ./internal/composition/...`: clean. `gofmt -l`: empty. `go mod tidy -diff`: exit
  0 in both modules.

Native Linux, Steam Deck and the race detector are unavailable on this machine; no in-game
result is claimed.

## 6. Git status snapshot

Branch **`AD/vector_arithmetics`**, HEAD **`c80b254d`** ("added dictionary word"), then
`6cc3352c` ("fixing my own comment"), `2f10f647` ("Docs"), then `84cf91e6` ("Renamed zones to
zone_services (#58)"), which is `master` and `origin/master`. The two newest commits are the
owner's own, made while the session ran; neither touches Batch P.

`git status --short --untracked-files=all`: 43 modified files (22 production, 18 test, 2
backlog documents, this file) and 11 untracked files (the plan, 2 test helpers, 8 `vec2` test
files). **Nothing staged.** The assistant performed no Git
mutation; `git archive` was used once to export HEAD into gitignored scratch.

## 7. Rejections / things the user declined

Do not re-propose any of these.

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

**Review items still open:** none once Batch P is committed.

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
- The review still holds four links to source files that later batches removed
  (`manualZoneSave.go` twice, `getManualZones_test.go`, `webTopology.go`). They are evidence
  of the reviewed revision inside fixed findings and were left as they are.
**Recorded during Batch P, not assigned:**

- **Fractal with 8 players and 1 neutral zone is not reproducible.** Its components are
  bridged through a distance tie and the chosen pair changes between runs (`Bridge-B-C` in one
  run, `Bridge-G-H` in another). The generator hash guard pins 4 players and 6 neutrals and
  does not see it. Manual edits stored as deltas against a fresh generation rely on that
  generation being reproducible.
- The timing gate of this machine cannot resolve less than a few percent. If the owner wants
  certainty about the per-pixel loop, rerun the raster benchmark on a quiet desktop.
- `Vec2FromPolar` is a plain function and does not inline (two trigonometric calls). All its
  callers run once per zone.

## 9. Next recommended actions

1. **Owner:** review the Batch P working tree and commit it. Nothing else is needed: no
   generator version bump, no hash re-record, no golden update, no Wire regeneration. The
   assistant never stages, commits, creates or switches branches.
2. **After the commit:** delete `.agent/memories/batch-p/` and the plan
   `.agent/plans/batch-p-vec2-audit.md`; in the review, add the commit hash to §4.1, the §9 row
   and the progress paragraph.
3. **Owner request for this same branch (remind him first):** a separate rework of
   [zoneEditorGeometryService.go](../internal/services/connection_editor/zoneEditorGeometryService.go).
   His words, in substance: `otherZoneGuides` should return `models.Positions`; `offsets`
   should be a `Vec3` aliased the way `models.Position` aliases `Vec2`, or handled
   equivalently, not a list of floats; and the arithmetic of the service should become more
   readable in general. Nothing is inventoried or planned. Follow AGENTS.md §3.1: inventory,
   questions, scope read back, plan in `.agent/plans/`, independent review (GPT-6.3 Astra),
   owner approval, baseline, implement. Things to ask: whether the snap result must stay
   bit-identical; whether an extra slice allocation in `snapAxis` is acceptable (the owner's
   own comment in the code worries about it, and the snap runs per pointer event); the name
   and home of the `Vec3` alias; whether `Vec3` gets methods. Reuse the Batch P method: exact
   tests first, an export of HEAD as the old-code reference, mutation checks.
4. Afterwards: the owner's backlog (§8).

## 10. Carry-forward prompt

> Read [AGENTS.md](../AGENTS.md) first, then [this handoff](session-carry-forward.md). It is
> self-contained.
>
> **Batches A–O are CLOSED. Batch P (review §4.1, the `data.Vec2` audit) is implemented,
> verified and reviewed, and was left uncommitted on `AD/vector_arithmetics` for the owner.**
> Check `git status` and `git log` first: if the owner has committed it, never revisit or
> "improve" it; if he has review comments, handle exactly those.
>
> **First thing to say to the owner:** remind him of his separate request for this branch, the
> readability rework of `internal/services/connection_editor/zoneEditorGeometryService.go`
> (`otherZoneGuides` returning `models.Positions`, `offsets` as an aliased `Vec3`, clearer
> arithmetic). Nothing is planned for it. Follow AGENTS.md §3.1: inventory, ask every open
> question, summarize, plan in `.agent/plans/`, independent review, owner approval, baseline,
> and only then edit Go. §9 of the handoff holds the starting questions.
>
> **Baseline:** every suite green, lint 0, `wire diff` clean, coverage **6309 / 8619
> statements (73.1987%)** with Batch P in the tree (6312 / 8628 without it). Compare exact
> fractions and the uncovered count.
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
