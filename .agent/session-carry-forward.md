# Carry-forward: Batches A–P and the Gio pin are committed; the snap rework is implemented and awaits the owner's commit

Date: 2026-12-23 (evening).

On `AD/vector_arithmetics` the owner has committed Batch P (`10e5f0a7`) and the Gio pin that
fixes mouse drags on scaled Windows displays (`3135ea49`); he confirmed the fix in the
application and the pull-request pipeline is green.

**The snap rework of `zoneEditorGeometryService.go` is implemented, verified and independently
reviewed. It sits uncommitted in the working tree, nothing staged.** The owner reviews and
commits. The review has no open item.

Durable records, in order of authority: [AGENTS.md](../AGENTS.md), the
[review](backlog/review-gpt-6-astra-09-07.md) (one self-contained section per finding, one row
per batch in §9, the owner validation queue in §10),
[owner_findings.md](backlog/owner_findings.md) (the owner's open backlog) and
[test_observations.md](backlog/test_observations.md). The plan of the snap rework
([zone-editor-snap-rework.md](plans/zone-editor-snap-rework.md), untracked, all phases
complete) stays until the owner has committed; what matters later is repeated here.

## 1. Session goal

**This session (2026-12-23, second half):** the owner's readability rework of the zone
editor's drag snap, from the last open questions to the final gate.

**Earlier the same day:** Batch P housekeeping, and finding and fixing the mouse-drag bug
(a Gio regression), both committed by the owner since.

**Next session:** whatever the owner's review of the snap rework raises. After his commit the
branch holds nothing open from the assistant's side; the owner's backlog is next (§8).

## 2. Fixes applied

- **The snap no longer depends on map order**
  ([zoneEditorGeometryService.go](../internal/services/connection_editor/zoneEditorGeometryService.go)).
  When two zones offered equally near guides, the old code held whichever the map handed out
  first, so one drag could land in two places (measured: 1784 against 216 of 2000 calls). The
  lower guide is now always held. Rule in full: the smaller move wins; of equal moves the
  lower guide line; on one line reached from two snap points of the dragged zone, the order
  leading edge, centre, trailing edge. The grid rule is unchanged.
- **Mouse drags on a scaled Windows display** (committed in `3135ea49`). Gio `v0.10.3` kept a
  `SetCapture` call on press while only the window thread was DPI aware, and Windows then
  delivered the positions between press and release divided by the display scale. Fixed by
  pinning `gioui.org v0.10.4-0.20261015042732-c170b581d523` (upstream `c170b581`, in no tag
  yet). Measured with real mouse input at 175% scaling: `v0.10.2` and the fix exact,
  `v0.10.3` a 20 px step as 11 to 12 px. The DPI explanation is upstream's, not measured.

## 3. Features added / changed

### Snap rework (uncommitted)

**The pass.** `SnapPosition` reads as four steps: the dragged zone's three snap points
(`zoneSnapPoints`: its centre and the two opposite corners of its bounding square, so on each
axis leading edge, centre, trailing edge), the nearest guide of another zone for both axes
(`nearestZoneGuide`, compared by `isNearerGuide`), the nearest grid line for both axes
(`nearestGridLine`), and one decision per axis (`resolveAxis`: a guide within 9 px wins, else
a grid line within 4 px, else the axis stays). `otherZoneGuides`, `snapAxis`, the float offset
array, both guide slices, the `gridStep > 0` guard and the three inline comments are gone.

**Around it.**

- [ZoneEditorSnapResult](../internal/models/zoneEditorSnapResult.go): `Position`, `Guide` (one
  position: `Guide.X` a vertical line, `Guide.Y` a horizontal one), `HasGuideX`, `HasGuideY`.
  A component of `Guide` is zero when its flag is false.
- The dialog keeps the last result in one field, `lastSnap`
  ([zoneEditorSnapState.go](../app/gui/dialogs/zoneEditorSnapState.go)); the copy into four
  fields is gone. Test export: `SnapGuides() (guide models.Position, xActive, yActive bool)`.
- [vec2.go](../internal/helpers/data/vec2.go): `Round()` (`math.Round` per component; an
  integer vector is returned unchanged, because `float64` cannot hold every `int64`).
- [numericInterface.go](../internal/helpers/data/numericInterface.go):
  `IsIntegerType[T INumeric]() bool`. **This is the owner's own edit, made while the
  implementation ran:** he moved the integer check out of `Round` into this function. It
  stands as he wrote it; the assistant added its test file.
- The handler, its interface, the DTO and the mocks pass the result through by type and are
  untouched. No Wire, generator, golden, hash or schema change.

**Owner decisions (2026-12-23).** One pass over both axes; no guide slice (0 allocations);
no `Vec3` in any form; the reshaped result with two flags; the dialog storing the result; the
tie rule above; last-bit differences acceptable (none occurred); `Vec2.Round()`; the guard
dropped and the grid correction computed always; the benchmark appended to
`zoneEditorGraph_test.go`; a rendered-pixel test for the guide overlay, no golden image.

**Proof that nothing else changed.** The reworked service against a verbatim copy of the old
code that takes the zones in a given order (the copy was first shown equal to the old service
on 2,000,000 inputs):

- 2,000,000 continuous inputs (1 to 6 other zones, radius 8 to 120) and 2,000,000 half-pixel
  lattice inputs with one other zone: identical in every bit of position, guides and flags.
- 300,000 lattice inputs with 2 to 4 other zones: the 287,999 where the old code has one
  answer give that answer. In the 12,001 where it depended on the order, each axis gives an
  answer the old code could give for that axis, on the lowest guide, the same on every repeat.
- 600 degenerate inputs (radius zero, negative, denormal, huge, infinite, NaN; nil map, empty
  map, map with only the dragged zone): identical in every bit.
- One bit is not fixed: guides at `-0` and `+0` compare equal, so with zones on both the sign
  of a reported zero guide follows the visiting order. It draws the same line.

**Cost.** Allocations per call: 0 (before: 2 with 2 other zones, 6 with 8, 10 with 32, up to
3968 B). Time, informational only (binaries compiled once, pinned, four interleaved rounds,
fastest sample): 158, 436 and 1460 ns against 257, 967 and 3585 ns. `Round` is inlinable but
the compiler does not inline it at its one call site (three calls per snap).

**Things learned on the way.**

- With snap on, an axis is practically never left free: the dragged zone's snap points are 3.5
  grid steps apart, so one is always within a quarter step (radius / 14) of a grid line, and
  the grid holds within 4 px. "Nothing in reach" needs a radius above 56 px. That branch had
  no test; it has one now. The behaviour is unchanged.
- The GPU does not rasterize one state twice alike: two frames of an unchanged dialog differ
  in about 5,000 pixels by up to 7 levels per channel. A pixel comparison needs a tolerance
  (20 here; a guide line moves a pixel by at least 52).

### Gio pin (committed in `3135ea49`)

- `gioui.org v0.10.4-0.20261015042732-c170b581d523`: six upstream commits past `v0.10.3` (the
  capture fix, text segmentation by script, recovery from a lost GPU device, an XKB compose
  fix on Linux, an Android fix, one test-only change). No other module moved, no golden moved.
- **Why no test caught it, and why none was added:** the GUI harness injects synthetic events
  into an auxiliary `input.Router` and never enters Gio's OS backend, headed mode included;
  its drags are touch-sourced. The owner declined a regression test (§7).
- **Dependabot:** before accepting a Gio update, confirm it contains `c170b581` and check a
  mouse drag on a scaled display. A local probe exists on the owner's machine
  (`go run ./.agent/memories/tools/dragprobe 3`, gitignored; it takes the real mouse for about
  two seconds and must print `worstDragErrorPx=0.0` with `windowDpi` above 96).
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
  `Vec2[int]` as an index pair; `SnapPosition`, `snapAxis`, `otherZoneGuides` (left to the
  owner's separate rework, the first section above); `squarePerimeterPoint`,
  `evenChainCircumradius`, the Delaunay determinant;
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

**This session, uncommitted, nothing staged** (`git diff --shortstat`: 14 tracked files, plus 3
new files):

Production (8):

- [zoneEditorGeometryService.go](../internal/services/connection_editor/zoneEditorGeometryService.go):
  the snap pass and its five private helpers.
- [zoneEditorGeometryServiceInterface.go](../internal/services/connection_editor/connection_editor_interfaces/zoneEditorGeometryServiceInterface.go):
  one doc sentence (the outcome does not depend on the order of `positions`).
- [zoneEditorSnapResult.go](../internal/models/zoneEditorSnapResult.go): `Guide`.
- [vec2.go](../internal/helpers/data/vec2.go): `Round()`.
- [numericInterface.go](../internal/helpers/data/numericInterface.go): `IsIntegerType` (the
  owner's edit).
- [zoneEditorSnapState.go](../app/gui/dialogs/zoneEditorSnapState.go),
  [zoneEditorSnap.go](../app/gui/dialogs/zoneEditorSnap.go): `lastSnap`.
- [zoneEditorDialog_testexports.go](../app/gui/dialogs/zoneEditorDialog_testexports.go),
  [window_testexports.go](../app/gui/editor/window_testexports.go): `SnapGuides()` (test-only
  files, counted with the production tree because they live there).

Tests (6): see §5.

Documents: [review](backlog/review-gpt-6-astra-09-07.md) (two sentences: the disposition of the
`Vec3` comments is resolved, and the Batch P note that called the snap functions deferred),
[plans/zone-editor-snap-rework.md](plans/zone-editor-snap-rework.md) (new, untracked), this
file (rewritten).

**Gitignored `.agent/memories/` (this machine only):** `settled-decisions.md`,
`tooling-and-shell.md`, `gui-and-tests.md` (updated); `tools/dragprobe/` (kept);
`snap-rework/` (the scratch comparison tests, the mutation script and two gate logs, 152 KB:
**delete once the owner has committed**).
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

**This session (snap rework), new or extended:**

- `test/unit/internal/services/connection_editor/zoneEditorGeometryService/snapPosition_test.go`:
  three tests with 25 exact cases, each asserting the whole result. The five ways two zones
  line up, per axis; the hold rules (thresholds, grid tie, guide over grid, both axes, the
  dragged zone's own entry, no other zone, the two same-line ties, no guide leaking into an
  axis that holds none); and an every-call test that runs each case 500 times over two maps
  filled in opposite orders. Radii 35 and 70 put the grid on whole pixels, so every
  expectation is a literal. `common_test.go`: three radius constants.
- `test/unit/internal/helpers/data/vec2/round_test.go` (new, 8 tests) and
  `test/unit/internal/helpers/data/numericInterface/isIntegerType_test.go` (new, 4 tests).
- `test/integration/gui/zoneEditorDialog_integration_test.go`: the dialog reports the held
  line; a snap after snapping is switched off reports no guide; and
  `TestWhenGuidesAreHeld_TheOverlayDrawsALineAtEachOfThem` (both guides, vertical only,
  horizontal only), which rasterizes the dialog with and without the guides and requires the
  changed pixels to be exactly the expected column and row. The canvas origin is measured
  without the overlay, by a click in Add zone mode. Not parallel (headless GPU).
- `test/performance/zoneEditorGraph_test.go`:
  `BenchmarkZoneEditorGeometryService_SnapPosition` (2, 8, 32 other zones; no build tag).

**How they were checked.** Written first and run on the old code: every case passes there
except the two tie cases, which fail with two distinct results. 26 mutations of the snap
pass, 8 of the dialog's snap code and 6 of `Round` / `IsIntegerType` are all killed. Three
mutations survived on the way and each produced a better test.

**Batch P's tests, committed in `10e5f0a7`, for reference:**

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
the final tree), all green:**

- `go build ./...`, `go vet ./...`: exit 0.
- `go test ./test/unit/... -count=1` with coverage: exit 0, **6316 / 8618 statements in 72
  packages (73.2885%), 2302 uncovered.** Baseline at `3135ea49`: 6309 / 8617 (73.2157%), 2308
  uncovered. `zoneEditorGeometryService.go` 68 / 68 (67 / 68 before), `vec2.go` 45 / 45.
- `go test ./test/... -count=1`, `go test -tags=integration_test ./test/integration/...
  -count=1`, `go test -tags='integration_test,gui' ./test/integration/gui/... -count=1`: exit
  0, no `.failure` file, no golden touched.
- `go run ./cmd/testlayoutcheck .`: passed. `golangci-lint run ./...`: 0 issues, exit 0.
  `wire diff ./internal/composition/...`: clean. `gofmt -l`: empty. `go mod tidy -diff`: exit
  0 in both modules.
- The integration, GUI, Wire and tidy steps ran on the tree just before the `IsIntegerType`
  test file was added; build, vet, the unit suite with coverage, the untagged suite, the
  layout check, lint and `gofmt` were repeated after it.
- CI lints without build tags and does not see the tagged files. Linted here with the tags on,
  the touched tagged files carry exactly the findings they carry at HEAD (`funcorder` and
  `godot` patterns that predate this work).

Native Linux, Steam Deck and the race detector are unavailable on this machine; no in-game
result is claimed. The snap change is plain Go arithmetic with no platform code.

## 6. Git status snapshot

Branch **`AD/vector_arithmetics`**, HEAD **`3135ea49`** ("Quick fix for the mouse dragging zone
bug", the Gio pin, the owner's commit, level with `origin/AD/vector_arithmetics`), then
`10e5f0a7` (Batch P), `c80b254d`, `6cc3352c`, `2f10f647`, then `84cf91e6` ("Renamed zones to
zone_services (#58)"), which is `master`.

`git status --short --untracked-files=all`:

```
 M .agent/backlog/review-gpt-6-astra-09-07.md
 M .agent/session-carry-forward.md
 M app/gui/dialogs/zoneEditorDialog_testexports.go
 M app/gui/dialogs/zoneEditorSnap.go
 M app/gui/dialogs/zoneEditorSnapState.go
 M app/gui/editor/window_testexports.go
 M internal/helpers/data/numericInterface.go
 M internal/helpers/data/vec2.go
 M internal/models/zoneEditorSnapResult.go
 M internal/services/connection_editor/connection_editor_interfaces/zoneEditorGeometryServiceInterface.go
 M internal/services/connection_editor/zoneEditorGeometryService.go
 M test/integration/gui/zoneEditorDialog_integration_test.go
 M test/performance/zoneEditorGraph_test.go
 M test/unit/internal/services/connection_editor/zoneEditorGeometryService/common_test.go
 M test/unit/internal/services/connection_editor/zoneEditorGeometryService/snapPosition_test.go
?? .agent/plans/zone-editor-snap-rework.md
?? test/unit/internal/helpers/data/numericInterface/isIntegerType_test.go
?? test/unit/internal/helpers/data/vec2/round_test.go
```

**Nothing staged.** The assistant performed no Git mutation; `git archive` was used to export
HEAD into gitignored scratch, since deleted. **The owner edits the tree while the assistant
works** (he did so in `vec2.go` and `numericInterface.go` this session): check `git status`
and file times before assuming a file is as the assistant left it.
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

**Review items still open:** none.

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

**Recorded during the snap rework, not assigned:**

- With snap on, an axis is left free only above a zone radius of 56 px (§3). Whether a dragged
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

1. **Owner:** review the snap rework in the working tree. A quick look in the application:
   snap on, drag a zone next to another one; green lines run through the edge or centre it
   holds, on one axis or both, and vanish on release. Then commit. Nothing else is needed: no
   generator version bump, no hash re-record, no golden update, no Wire regeneration. The
   assistant never stages, commits, creates or switches branches.
2. **After the commit:** delete `.agent/memories/snap-rework/` and the plan
   `.agent/plans/zone-editor-snap-rework.md`. If the owner wants this work listed as a batch,
   add a row to §9 of the review; today it is recorded in the review's §4 opening paragraph.
3. Afterwards: the owner's backlog (§8).

## 10. Carry-forward prompt

> Read [AGENTS.md](../AGENTS.md) first, then [this handoff](session-carry-forward.md). It is
> self-contained.
>
> **Batches A–P and the Gio pin are committed (`10e5f0a7`, `3135ea49`). On
> `AD/vector_arithmetics` one piece of work waits uncommitted for the owner: the snap rework
> of `internal/services/connection_editor/zoneEditorGeometryService.go`** (one pass over both
> axes, no guide slice, `ZoneEditorSnapResult` with one `Guide` position, `Vec2.Round`, the
> map-order tie fixed; §3 of the handoff). It is implemented, verified and reviewed. Check
> `git status` and `git log` first: if the owner has committed it, never revisit or "improve"
> it, delete `.agent/memories/snap-rework/` and `.agent/plans/zone-editor-snap-rework.md`; if
> he has review comments, handle exactly those. `IsIntegerType` in `numericInterface.go` is
> the owner's own edit: leave it as he wrote it.
>
> **The owner edits the working tree while you work.** Before assuming a file is as you left
> it, look at `git status` and the file. Never revert a change you did not make.
>
> **Baseline:** every suite green, lint 0, `wire diff` clean, coverage **6316 / 8618
> statements (73.2885%)**, 2302 uncovered, with the snap rework in the tree (6309 / 8617, 2308
> uncovered, at `3135ea49` without it). Compare exact fractions and the uncovered count.
>> **Hard rules (AGENTS.md §2), one line each:** never modify `data/`, the template schema or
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
