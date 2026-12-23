# Carry-forward: Batches A–P are CLOSED; the Gio mouse-drag pin awaits the owner's commit; the snap rework is scoped but not planned

Date: 2026-12-23.

Batch P is committed by the owner (`10e5f0a7`). Two things happened after it on
`AD/vector_arithmetics`:

1. **Mouse-drag bug, fixed and uncommitted.** Mouse drags on a scaled Windows display were
   broken by Gio `v0.10.3`. The repository now pins the upstream fix commit: one line in
   `go.mod`, two in `go.sum`, nothing staged. The owner reviews and commits.
2. **Snap rework of `zoneEditorGeometryService.go`, scoped, not planned.** The owner answered
   the first question round (§3); no plan exists and no Go file was edited for it.

Durable records, in order of authority: [AGENTS.md](../AGENTS.md), the
[review](backlog/review-gpt-6-astra-09-07.md) (one self-contained section per finding, one row
per batch in §9, the owner validation queue in §10),
[owner_findings.md](backlog/owner_findings.md) (the owner's open backlog) and
[test_observations.md](backlog/test_observations.md). The plan of the mouse-drag fix
([gio-mouse-drag-fix.md](plans/gio-mouse-drag-fix.md), untracked, all phases complete) stays
until the owner has committed; everything it holds that matters later is repeated here.

## 1. Session goal

**This session (2026-12-23):** Batch P housekeeping after the owner's commit; the first
question round of the snap rework; then, at the owner's request, finding and fixing the bug
that made zones dragged with the mouse jump to the top-left of the editor canvas.

**Next session:** whatever the owner's review of the Gio pin raises, then the snap rework of
[zoneEditorGeometryService.go](../internal/services/connection_editor/zoneEditorGeometryService.go):
ask the remaining questions (§8), read the scope back, write the plan, have it reviewed, get
the owner's approval, and only then edit Go.

## 2. Fixes applied

- **Mouse drags on a scaled Windows display** ([go.mod](../go.mod), [go.sum](../go.sum)).
  Symptom: a zone pressed with the mouse jumps to the top-left of the canvas and follows the
  cursor only far down-right; touch works; present on `master`, absent in `v0.3.9-alpha.3`.
  Cause: Gio `v0.10.3` (brought in by #54) made only the window thread per-monitor DPI aware
  and kept its `SetCapture` call on press, after which Windows delivers the positions between
  press and release divided by the display scale. Fix: pin
  `gioui.org v0.10.4-0.20261015042732-c170b581d523`, the upstream commit `c170b581`
  ("rely on implicit pointer capture", Gio issue 710), which no tag contains yet.
  - Measured with real mouse input at 175% scaling, in a window with no project code:
    `v0.10.2` and the fix commit report every drag sample on the exact pixel; `v0.10.3` reports
    a 20 px cursor step as 11 to 12 px and ends 458 px off. Press and release are exact in all
    three.
  - Taken from upstream, not measured: that the scaling is DPI virtualization switched on by
    `SetCapture`. Touch was not probed; the owner reports it unaffected.
  - By that mechanism every mouse drag in the application was affected, not only zones.

Batch P fixed no bug; it is a behaviour-preserving refactor.

## 3. Features added / changed

### Gio pin (uncommitted)

- `gioui.org` moves from `v0.10.3` to `v0.10.4-0.20261015042732-c170b581d523`. Gio's own
  requirements are identical at both versions, so no other module moves; `tools/go.mod` does
  not depend on Gio.
- Six upstream commits come with it: the capture fix, text segmentation by script, recovery
  from a lost GPU device, an XKB compose fix (Linux), an Android fix, one test-only change.
- **No golden moved** and no test changed. The gate is identical before and after (§5).
- **Why no test caught it, and why none was added:** the GUI harness injects synthetic events
  into an auxiliary `input.Router` and never enters Gio's Windows backend, headed mode
  included; its drags are also all touch-sourced. Only real OS input reaches the code that
  broke. The owner declined a regression test (§7).
- **Dependabot:** the pseudo-version sorts above `v0.10.3` and below `v0.10.4`. Before
  accepting a Gio update, confirm it contains `c170b581` and check a mouse drag on a scaled
  display. A local probe exists for that on the owner's machine
  (`go run ./.agent/memories/tools/dragprobe 3`, gitignored; it takes the real mouse for about
  two seconds and must print `worstDragErrorPx=0.0` with `windowDpi` above 96).

### Snap rework: decisions so far (owner, 2026-12-23; nothing planned or edited)

Subject: `SnapPosition`, `otherZoneGuides` and `snapAxis` in
[zoneEditorGeometryService.go](../internal/services/connection_editor/zoneEditorGeometryService.go).
`HitTestNode`, `HitTestEdge` and `buildEdges` already use `Vec2` and stay.

| Topic | Decision |
| --- | --- |
| Scope | The three snap functions **and** [ZoneEditorSnapResult](../internal/models/zoneEditorSnapResult.go) reshaped to one `Guide` position instead of `GuideX` / `GuideY`. The dialog, its test exports, the mocks and the tests follow. |
| Equivalence | Last-bit differences are acceptable (unlike Batch P). |
| Map-order tie | Fixed in this rework: on equal distance the lower coordinate wins. No sorting, no allocation. |
| Pass shape | One pass over both axes. Guides as one preallocated `models.Positions`; each candidate compared as a vector, the best kept per axis. `snapAxis` is replaced. |
| Offsets | **No `Vec3`.** One helper builds the three snap points of any zone (centre minus radius, centre, centre plus radius), used for the dragged zone and for the guides alike. |
| New `Vec2` methods | Allowed where they pay off; names and uses are proposed in the plan and approved there. |
| Benchmark | A GPU-free benchmark committed under `test/performance` (production API, no tag). Gate: allocs/op and B/op do not rise; timing is informational. |
| Process | As Batch P: one plan, exact tests first with mutation checks, old against new on an export of HEAD, reviews on `gpt-6.3-astra`, one owner review at the end, the two inline "Probably can just be a Vec3" comments removed. |

Measured on the current code (scratch test `.agent/memories/snap-rework/probe_test.go`,
gitignored):

- Allocations per `SnapPosition` call: 0 with 1 other zone, 2 with 2, 4 with 4, 6 with 8
  (896 B/op, about 700 ns), 8 with 16, 10 with 32 (3970 B/op, about 2560 ns). They come from
  the two guide slices growing by `append`.
- The tie: zones at x = 300 and x = 308, radius 38, dragged centre at x = 304. Same input,
  2000 calls: 1784 snapped to 300 and 216 to 308, because the guides are collected in map
  order and the first of two equal distances wins.
- Existing coverage of the snap: nine unit tests with `InDelta 1e-9`
  (`test/unit/.../zoneEditorGeometryService/snapPosition_test.go`), three GUI tests, no
  benchmark.

### Batch P (committed by the owner as `10e5f0a7`)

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

**This session, uncommitted, nothing staged:**

- [go.mod](../go.mod): the `gioui.org` requirement (1 line).
- [go.sum](../go.sum): its two checksum lines.
- [plans/gio-mouse-drag-fix.md](plans/gio-mouse-drag-fix.md): new, untracked; findings,
  decisions, review, all four phases complete, deployment steps.
- [review](backlog/review-gpt-6-astra-09-07.md): the Batch P commit hash `10e5f0a7` in the
  progress paragraph, in §4.1 and in the §9 row.
- `.agent/plans/batch-p-vec2-audit.md`: deleted (it was tracked by `10e5f0a7`, so it shows as
  an unstaged deletion).
- This file: rewritten.

No Go file, test, golden or data file was touched.

**Gitignored `.agent/memories/` (this machine only):** `gui-and-tests.md` (the Gio defect, the
check for future Gio bumps, the harness bypassing the OS backend), `tooling-and-shell.md`
(coverage figure), `settled-decisions.md` (the decisions of this session),
`tools/dragprobe/main.go` (the real-input probe, kept), `mouse-drag/` (probe results and three
gate logs, 192 KB: **delete once the owner has committed the pin**), `snap-rework/` (one
scratch test with the measurements of §3: keep until the snap rework is committed).

**Batch P, committed in `10e5f0a7`, for reference:**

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

## 5. Tests added or updated

**This session: none.** The Gio pin changes no project code, and the owner declined a
regression test for it (§7). The lists below are Batch P's, committed in `10e5f0a7`.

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

**Last full run (2026-12-23, Windows/amd64, Go 1.27.5, `GOAMD64=v1`, golangci-lint 2.14.0, on
the tree with the Gio pin), all green and identical to the baseline taken at `10e5f0a7` the
same hour:**

- `go build ./...`, `go vet ./...`: exit 0.
- `go test ./test/unit/... -count=1` with coverage: exit 0, **6309 / 8617 statements in 72
  packages (73.2157%)**, 2308 uncovered, before and after the pin. The handoff of 2026-12-22
  said 6309 / 8619: the owner's commit differs slightly from the tree measured then. 8617 is
  the figure to compare against.
- `go test ./test/... -count=1`, `go test -tags=integration_test ./test/integration/...
  -count=1`, `go test -tags='integration_test,gui' ./test/integration/gui/... -count=1`: exit
  0, no `.failure` file.
- `go run ./cmd/testlayoutcheck .`: passed. `golangci-lint run ./...`: 0 issues, exit 0.
  `wire diff ./internal/composition/...`: clean. `gofmt -l`: empty. `go mod tidy -diff`: exit
  0 in both modules.

Native Linux, Steam Deck and the race detector are unavailable on this machine; no in-game
result is claimed. The application itself was not driven with a real mouse after the pin: the
owner declined a second probe run and checks the drag by hand. The pin changes XKB compose
handling on Linux, so the Ubuntu job on the pull request is the Linux check.

## 6. Git status snapshot

Branch **`AD/vector_arithmetics`**, HEAD **`10e5f0a7`** ("updates for vector logic", Batch P,
the owner's commit, level with `origin/AD/vector_arithmetics`), then `c80b254d`, `6cc3352c`,
`2f10f647`, then `84cf91e6` ("Renamed zones to zone_services (#58)"), which is `master`.

`git status --short --untracked-files=all`:

```
 M .agent/backlog/review-gpt-6-astra-09-07.md
 D .agent/plans/batch-p-vec2-audit.md
 M .agent/session-carry-forward.md
 M go.mod
 M go.sum
?? .agent/plans/gio-mouse-drag-fix.md
```

**Nothing staged.** The assistant performed no Git mutation; `git archive` was used once to
export HEAD into gitignored scratch, since deleted.

## 7. Rejections / things the user declined

Do not re-propose any of these.

- **Gio mouse-drag fix (2026-12-23):** a regression test of any kind, the real-input one
  included (the owner: "it was not caused by this project logic - it was purely a library bug
  on a very specific environment"); staying on `v0.10.3` with a process-wide DPI override in a
  Windows-only file; going back to `v0.10.2`; pinning Gio `main`; a second probe run after the
  pin (the owner checks the drag himself).
- **Snap rework (2026-12-23):** a `Vec3` for the offsets, with or without an alias or a new
  method; keeping `snapAxis` per axis (with extracted arrays or with an axis selector); a
  bit-identical contract; leaving the map-order tie alone or deferring it; keeping
  `ZoneEditorSnapResult` as it is; a scratch-only benchmark.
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

**Review items still open:** none.

**Snap rework, still to ask before the plan** (the decisions already taken are in §3):

- The new shape of `ZoneEditorSnapResult`: one `Guide` position is decided; how "no guide on
  this axis" is expressed is not (two flags next to it is the obvious form).
- Whether the dialog's snap state and the `SnapGuides()` test export take the same shape.
- The tie rule's reach: it is decided for zone guides. The grid has no map-order problem (it
  keeps the first of the dragged zone's three points); confirm it stays as it is.
- The return type of the shared three-points helper, the names of any new `Vec2` method, and
  the file name of the benchmark: propose them in the plan.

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

**Recorded during the Gio pin, not assigned:**

- The GUI suite cannot see a platform input defect: it never enters Gio's OS backend, and its
  drags are touch-sourced. This is a property of the harness, not a gap to close without the
  owner asking.
- The pin is to an untagged upstream commit. Dependabot will offer the next Gio tag; it is
  expected to contain the fix, which has to be checked rather than assumed.
- Linux was not built or run with the pinned Gio on this machine.

## 9. Next recommended actions

1. **Owner:** check the fix by hand (`go run .`, open the zone editor, drag a zone and a
   scrollbar thumb with the mouse), then review and commit `go.mod` and `go.sum`. Nothing else
   is needed: no test, no golden, no generator version bump, no Wire regeneration. On the pull
   request the Ubuntu jobs must be green. The assistant never stages, commits, creates or
   switches branches.
2. **After that commit:** delete `.agent/memories/mouse-drag/` and the plan
   `.agent/plans/gio-mouse-drag-fix.md`.
3. **Snap rework of
   [zoneEditorGeometryService.go](../internal/services/connection_editor/zoneEditorGeometryService.go)**
   (same branch, its own plan). The first question round is answered (§3). Next: ask what is
   left (§8), read the whole scope back, write the plan in `.agent/plans/`, have it reviewed on
   `gpt-6.3-astra`, get the owner's approval, take the baseline, and only then edit Go. Reuse
   the Batch P method: exact tests first, an export of HEAD as the old-code reference, mutation
   checks. The reshaped `ZoneEditorSnapResult` reaches
   [zoneEditorSnap.go](../app/gui/dialogs/zoneEditorSnap.go), `zoneEditorSnapState.go`, the
   dialog's test exports, the handler and geometry-service mocks under `test/test_helpers`, and
   the unit and GUI tests that read `GuideX` / `GuideY`.
4. Afterwards: the owner's backlog (§8).

## 10. Carry-forward prompt

> Read [AGENTS.md](../AGENTS.md) first, then [this handoff](session-carry-forward.md). It is
> self-contained.
>
> **Batches A–P are CLOSED (Batch P is the owner's commit `10e5f0a7`). On
> `AD/vector_arithmetics` one change waits uncommitted for the owner: the Gio pin that fixes
> mouse drags on scaled Windows displays (`go.mod` one line, `go.sum` two).** Check
> `git status` and `git log` first: if the owner has committed it, never revisit or "improve"
> it, delete `.agent/memories/mouse-drag/` and `.agent/plans/gio-mouse-drag-fix.md`; if he has
> review comments, handle exactly those. Never add a regression test for it: declined.
>
> **Then the snap rework** of
> `internal/services/connection_editor/zoneEditorGeometryService.go`. Its first question round
> is answered (§3 of the handoff: one two-axis pass, guides as `models.Positions`, no `Vec3`,
> `ZoneEditorSnapResult` reshaped to one `Guide` position, the map-order tie fixed, last-bit
> differences accepted, a committed benchmark). No plan exists. Follow AGENTS.md §3.1: ask
> what §8 lists as still open, read the whole scope back, plan in `.agent/plans/`, independent
> review, owner approval, baseline, and only then edit Go.
>
> **Baseline:** every suite green, lint 0, `wire diff` clean, coverage **6309 / 8617
> statements (73.2157%)**, 2308 uncovered, at `10e5f0a7` and with the Gio pin alike. Compare
> exact fractions and the uncovered count.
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
> - The GUI suite injects events into an auxiliary router and never enters Gio's OS backend: a
>   green GUI run says nothing about real mouse or touch input. Anything that moves the real
>   mouse (the local drag probe) needs the owner's consent each time.
