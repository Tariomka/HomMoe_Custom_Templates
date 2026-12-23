# Zone editor snap rework

Make the drag snap in
[zoneEditorGeometryService.go](../../internal/services/connection_editor/zoneEditorGeometryService.go)
readable and vector-based: one pass over both axes, no intermediate slices, a result that
carries its guides as one position, and an outcome that no longer depends on map order.
Scope: `SnapPosition` and its private helpers, `models.ZoneEditorSnapResult`, one new
`data.Vec2` method, the dialog code that consumes the result, their tests and one benchmark.

## For Future Agents

As work proceeds: mark checkboxes `- [x]` as items complete; when a phase is done,
set its status to `Complete` and write its **Phase Summary** (what was done, key
decisions, anything needed to continue with zero context); run the phase's
**Verification Plan** and record the result before moving on. When all phases are
done, fill in **Final Recap** and **Deployment Plan**.

The assistant never stages, commits, pushes, stashes or switches branches (AGENTS.md §2.5).
Everything stays uncommitted for the owner's single review at the end.

## Decisions (owner, 2026-12-23)

| Topic | Decision |
| --- | --- |
| Scope | `SnapPosition`, `otherZoneGuides`, `snapAxis`, and `models.ZoneEditorSnapResult`. `HitTestNode`, `HitTestEdge`, `BuildGeometry`, `buildEdges` and `GridStep` are not touched. |
| Pass shape | One pass over both axes. `snapAxis` is replaced. |
| Guides | **No slice.** The pass walks the zone map and builds each zone's three points on the stack. `otherZoneGuides` disappears. 0 allocations. |
| Offsets | **No `Vec3`.** One helper builds the three snap points of any zone; it serves the dragged zone and the guides alike. |
| Result shape | `Position`, `Guide` (one `models.Position`), `HasGuideX`, `HasGuideY`. A component of `Guide` is 0 when its flag is false. |
| Dialog state | The dialog stores the last `models.ZoneEditorSnapResult` in one field. `SnapGuides()` returns `(guide models.Position, xActive, yActive bool)`. |
| Tie rule | Zone guides: the smaller move wins; on equal moves the lower guide line wins; on the same line reached from two of the dragged zone's points, the order leading edge, centre, trailing edge decides (today's order). The grid keeps its rule. |
| Equivalence | Last-bit differences are acceptable. (None is expected: see **Design check**.) |
| New method | `Vec2.Round()`, with its own unit tests. |
| Simplifications | The `gridStep > 0` guard goes. The grid correction is computed for both axes always, not only for an axis without a zone guide. |
| Benchmark | Appended to [zoneEditorGraph_test.go](../../test/performance/zoneEditorGraph_test.go), production API, no build tag. Gate: allocs/op and B/op; timing is informational. |
| Process | One plan, exact tests first, mutation checks, old against new, plan and implementation reviewed on `gpt-6.3-astra`, one owner review at the end. |

Declined, do not re-propose: a `Vec3` in any form; a per-axis `snapAxis` over extracted arrays
or with an axis selector; a guide slice; a bit-identical contract; leaving or deferring the
tie; keeping `ZoneEditorSnapResult` as it is; mirroring the result into separate dialog
fields; a scratch-only benchmark; a separate benchmark file.

## The code today

`SnapPosition` builds `offsets := [3]float64{-radius, 0, radius}`, has `otherZoneGuides` append
three X and three Y coordinates per other zone to two growing slices, and calls `snapAxis` once
per axis. `snapAxis` takes the candidate with the smallest absolute correction, first one wins,
zone guides before the grid.

Measured at HEAD (`3135ea49`):

- **Allocations per call:** 2 with 2 other zones (128 B), 6 with 8 (896 B), 10 with 32
  (3968 B). The snap runs once per pointer event of a drag.
- **Map-order dependence:** the guides are collected in map order and the first of two equal
  corrections wins. Zones at x = 300 and x = 308, radius 38, dragged centre at x = 304: the
  same call returned x = 300 in 1784 of 2000 runs and x = 308 in 216.
- **Coverage:** 67 of 68 statements of the file. The uncovered one is the last line of
  `snapAxis` (nothing in reach). It needs a radius above 56 px: the dragged zone's snap points
  are 3.5 grid steps apart, so one of them is always within a quarter step (radius / 14) of a
  grid line, and the grid threshold is 4 px.
- **Tests:** nine unit tests with `InDelta 1e-9`, three GUI tests, no benchmark.

## Target design

### `internal/helpers/data/vec2.go`

```go
// Round rounds both components to the nearest integer, halves away from zero: [math.Round].
// An integer vector is returned as it is.
func (this Vec2[T]) Round() Vec2[T] {
	if T(1)/2 == 0 { // integer components are whole already, and float64 cannot hold every int64
		return this
	}
	this.X = T(math.Round(float64(this.X)))
	this.Y = T(math.Round(float64(this.Y)))
	return this
}
```

The integer check is there because `INumeric` admits `int64` and `uint64`: a round trip
through `float64` turns 9007199254740993 into 9007199254740992. `ToPointRounded` is left as it
is.

**As built.** While the implementation ran, the owner moved the check into its own function in
`numericInterface.go`, `func IsIntegerType[T INumeric]() bool { return T(1)/2 == 0 }`, and
`Round` now starts with `if IsIntegerType[T]() { return this }`. That is his edit and stands as
written; the assistant added the dedicated test file for the new function.

### `internal/models/zoneEditorSnapResult.go`

```go
// ZoneEditorSnapResult is the outcome of snapping a dragged zone's center.
// Guide carries the alignment lines the zone is holding onto: Guide.X is a
// vertical line, Guide.Y a horizontal one. A component is only meaningful when
// the matching HasGuide flag is set, and is zero otherwise.
type ZoneEditorSnapResult struct {
	Position  Position
	Guide     Position
	HasGuideX bool
	HasGuideY bool
}
```

### `zoneEditorGeometryService.go`

```go
func (this *ZoneEditorGeometryService) SnapPosition(
	position models.Position,
	positions map[string]models.Position,
	zoneRadius float64,
	draggedZone string) models.ZoneEditorSnapResult {
	if zoneRadius <= 0 {
		return models.ZoneEditorSnapResult{Position: position}
	}

	snapPoints := zoneSnapPoints(position, zoneRadius)
	guideMove, guide := nearestZoneGuide(snapPoints, positions, draggedZone, zoneRadius)
	gridMove := nearestGridLine(snapPoints, this.GridStep(zoneRadius))

	result := models.ZoneEditorSnapResult{}
	result.Position.X, result.Guide.X, result.HasGuideX = resolveAxis(position.X, guideMove.X, guide.X, gridMove.X)
	result.Position.Y, result.Guide.Y, result.HasGuideY = resolveAxis(position.Y, guideMove.Y, guide.Y, gridMove.Y)
	return result
}

// zoneSnapPoints returns the three points a zone aligns by: its center and the
// two opposite corners of its bounding square, lowest coordinates first. On each
// axis their components are the zone's leading edge, center and trailing edge.
func zoneSnapPoints(center models.Position, radius float64) [3]models.Position {
	reach := data.NewVec2(radius, radius)
	return [3]models.Position{center.Subtract(reach), center, center.Add(reach)}
}

// nearestZoneGuide finds, per axis, the smallest move that puts a snap point of
// the dragged zone on a snap point of another zone, and the line it lands on.
func nearestZoneGuide(
	snapPoints [3]models.Position,
	positions map[string]models.Position,
	draggedZone string,
	radius float64) (move, guide models.Position) {
	move = data.NewVec2(math.MaxFloat64, math.MaxFloat64)
	for name, center := range positions {
		if name == draggedZone {
			continue
		}
		for _, candidate := range zoneSnapPoints(center, radius) {
			for _, point := range snapPoints {
				delta := candidate.Subtract(point)
				if isNearerGuide(delta.X, candidate.X, move.X, guide.X) {
					move.X, guide.X = delta.X, candidate.X
				}
				if isNearerGuide(delta.Y, candidate.Y, move.Y, guide.Y) {
					move.Y, guide.Y = delta.Y, candidate.Y
				}
			}
		}
	}
	return move, guide
}

// isNearerGuide reports whether a move onto a guide beats the best one so far:
// the smaller move wins, and of two equal moves the lower guide, which keeps
// the outcome independent of the order the zones are visited in.
func isNearerGuide(move, guide, bestMove, bestGuide float64) bool {
	distance, bestDistance := math.Abs(move), math.Abs(bestMove)
	return distance < bestDistance || (distance == bestDistance && guide < bestGuide)
}

// nearestGridLine finds, per axis, the smallest move that puts a snap point of
// the dragged zone on a grid line.
func nearestGridLine(snapPoints [3]models.Position, step float64) models.Position {
	nearest := data.NewVec2(math.MaxFloat64, math.MaxFloat64)
	for _, point := range snapPoints {
		move := point.DivideScalar(step).Round().MultiplyScalar(step).Subtract(point)
		if math.Abs(move.X) < math.Abs(nearest.X) {
			nearest.X = move.X
		}
		if math.Abs(move.Y) < math.Abs(nearest.Y) {
			nearest.Y = move.Y
		}
	}
	return nearest
}

// resolveAxis settles one axis: a zone guide within reach wins over the grid,
// and with neither in reach the value stays where it is.
func resolveAxis(value, guideMove, guide, gridMove float64) (snapped, heldGuide float64, holdsGuide bool) {
	if math.Abs(guideMove) <= zoneSnapThresholdPx {
		return value + guideMove, guide, true
	}
	if math.Abs(gridMove) <= gridSnapThresholdPx {
		return value + gridMove, 0, false
	}
	return value, 0, false
}
```

Names are proposals; the owner approves them with this plan. The two inline
"Probably can just be a Vec3" comments and the comment on `otherZoneGuides` go with the code
they sit on. Constants and their comments stay.

**Why the tie rule needs no third comparison.** Two candidates equal in move size and in guide
line can differ only in the sign of the move, that is in which snap point of the dragged zone
they start from. The innermost loop visits those points in fixed order (leading edge, centre,
trailing edge) for every guide, so the first candidate with the winning key is always the one
from the earliest point, whatever the order of the zones. The comparison is strict otherwise,
so nothing replaces it. The result is fixed as a number; one bit is not: guides at `-0` and
`+0` compare equal, so with zones on both the sign of a reported zero guide follows the visiting
order. It draws the same line.

**Why the guard can go.** `GridStep` is `radius * 2 / 7`, positive for every positive radius
down to the denormal range. With a zero step the division gives an infinity or NaN, every
comparison with NaN is false, the correction stays at its initial maximum and the axis is not
snapped: the outcome the guard produced.

### `app/gui/dialogs`

`zoneEditorSnapState` holds `lastSnap models.ZoneEditorSnapResult` in place of `snapGuideX`,
`snapGuideY`, `snapGuideXActive`, `snapGuideYActive`.

```go
func (this *ZoneEditorDialog) snapDraggedPosition(pos models.Position) models.Position {
	this.lastSnap = models.ZoneEditorSnapResult{}
	if !this.snapBool.Value {
		return pos
	}

	this.lastSnap = this.zoneHandler.SnapZoneEditorPosition(dtos.ZoneEditorSnapRequestDto{...})
	return this.lastSnap.Position
}
```

`drawSnapGuides` reads `this.lastSnap.HasGuideX` / `.Guide.X` and the Y pair. The test export
becomes `SnapGuides() (guide models.Position, xActive bool, yActive bool)`, in
[zoneEditorDialog_testexports.go](../../app/gui/dialogs/zoneEditorDialog_testexports.go) and in
the `IZoneEditorDialog` interface of
[window_testexports.go](../../app/gui/editor/window_testexports.go).

The handler, the handler interface, the DTO, the mocks under `test/test_helpers` and both
handler unit tests pass the result through by type and need no edit.

## Design check (done before this plan was written)

A scratch prototype of the design above, in the gitignored `.agent/memories/snap-rework`, was
run against the service at HEAD and against a verbatim copy of the HEAD code that takes the
zones in a given order. No repository file was touched.

| Check | Result |
| --- | --- |
| The ordered copy is the HEAD code | 2,000,000 inputs where HEAD is deterministic: same bits |
| Continuous coordinates, 1 to 6 other zones, radius 8 to 120 | 2,000,000 inputs: prototype and HEAD identical in every bit of the position, the guides and the flags. Reached: a guide on both axes 990,725 times, on one axis 646,592, grid 549,689, nothing in reach 136,244 |
| Half-pixel lattice, one other zone, radius 8 to 88 (ties frequent, HEAD deterministic) | 2,000,000 inputs identical |
| Half-pixel lattice, 2 to 4 other zones | 300,000 inputs. HEAD gives one answer under every ordering in 287,999: the prototype gives that answer. HEAD depends on the ordering in 12,001: the prototype gives, per axis, an answer HEAD can give, always the one on the lowest guide, and the same one on every repeat |
| Allocations | 0 with 2, 8 and 32 other zones |
| Timing (informational, noisy laptop) | 2 zones 210 to 185 ns, 8 zones 700 to 430 ns, 32 zones 2520 to 1750 ns |
| Inlining | `zoneSnapPoints`, `isNearerGuide`, `resolveAxis` and `math.Round` inline |

So the only behaviour change is the one asked for: where HEAD's answer depended on map order,
the answer is now fixed. Not yet covered by those runs and added to the Phase 3 comparison:
radii at and below zero and in the denormal range, a nil map, a map holding only the dragged
zone.

## Review

Independent plan review on `gpt-6.3-astra`, 2026-12-23: APPROVE WITH CHANGES. The reviewer
reran the scratch checks, confirmed every stated expectation of Phase 1 by hand, found no
omitted consumer of the reshape and no input that breaks the tie argument. Its findings, all
applied in this plan:

1. `Vec2.Round()` corrupted integers beyond 2^53: integer vectors are now returned unchanged,
   with tests beyond 2^53, and the rounding mutation targets a positive half.
2. The scratch package would stop compiling after the reshape, and the comparison could end up
   testing the service against itself: Phases 3 and 4 now say exactly what is compared.
3. Three mutations were not killed by the listed tests (the X/Y swap on a symmetric fixture,
   the leaked guide on an untouched axis, the tie clause on an unlucky map order): asymmetric
   fixtures, a far zone on the untouched-axis test and both insertion orders are added.
4. The equivalence and determinism claims are qualified (the `-0` guide above, the inputs the
   first runs did not cover).
5. The rendered guide lines were checked by no automated test: the owner chose a GPU test that
   compares rendered pixels with and without a held guide (Phase 4), no golden image.
6. The comment of `zoneSnapPoints` no longer says "nearest the origin".

Independent implementation review on `gpt-6.3-astra`, 2026-12-23: APPROVE WITH CHANGES, no
finding against the production code. Its findings were all about tests and wording, and all
are applied:

1. The pixel test took the canvas origin from the changed pixels themselves, so an overlay
   shifted as a whole passed. The origin is now measured without the overlay (a click in Add
   zone mode places a zone at the clicked spot in canvas coordinates), and a whole-overlay
   shift fails.
2. Swapped guide flags in the drawing code passed, because only "none" and "both" were
   rendered. Vertical-only and horizontal-only cases are added.
3. Two parts of the tie rule had no test that tells them apart: a nearer higher guide against
   a farther lower one from another zone, and the centre against the trailing edge. Both are
   added; the first needed the every-call form, since a wrong rule only shows for one of the
   two map orders.
4. A phase summary said the result is "one of HEAD's answers" where the check is per axis.
   Corrected below.
5. The signed extremes of `int64` were not both tested. Added.
6. A stale sentence in the review document. Updated in Phase 5.

**Approval.** The owner approved this plan on 2026-12-23, names included, and chose the
rendered-pixel test for the guide overlay.

## Files

**Production (7):** `internal/helpers/data/vec2.go`,
`internal/models/zoneEditorSnapResult.go`,
`internal/services/connection_editor/zoneEditorGeometryService.go`,
`app/gui/dialogs/zoneEditorSnapState.go`, `app/gui/dialogs/zoneEditorSnap.go`,
`app/gui/dialogs/zoneEditorDialog_testexports.go`, `app/gui/editor/window_testexports.go`.
One doc sentence in
`internal/services/connection_editor/connection_editor_interfaces/zoneEditorGeometryServiceInterface.go`
(the result does not depend on the order of `positions`).

**Tests:** `test/unit/internal/helpers/data/vec2/round_test.go` (new),
`test/unit/internal/services/connection_editor/zoneEditorGeometryService/snapPosition_test.go`,
`test/integration/gui/zoneEditorDialog_integration_test.go`,
`test/performance/zoneEditorGraph_test.go`.

**Not touched:** `data/`, `internal/entities/template_entity/`, `internal/registry/`, Wire, the
generator, `GeneratorOutputVersion`, the hash fixture, goldens.

## Phase 1: Pin the behaviour on the code at HEAD

Status: Complete

Tests first, in the current result shape (`GuideX` / `GuideY`), so that they run against the
old code before anything else changes.

- [x] Extend `snapPosition_test.go` with exact tests. Each asserts the whole result with one
      `assert.Equal`. The fixtures use radius 35 (grid step exactly 10) and radius 70 (step
      exactly 20), so every expectation is a literal number and no test restates the formula.
      The dragged zone sits at 0 on the axis not under test, which lies on a grid line and is
      far from every guide.
  - Table, run for X and mirrored for Y, radius 38, one other zone at (350, 600) for X and at
    (600, 350) for Y, so that a comparison reading the wrong component finds no guide. The
    dragged centre 3 px off each of the five alignments (other centre −2r, −r, 0, +r, +2r):
    snapped coordinate and held guide. In the three alignments where several guides tie, the
    lowest is reported (350 at +r, 312 at 0, 312 at −r).
  - Zone threshold, radius 35: a move of exactly 9 px holds the guide; 9.5 px does not and
    the grid takes the axis (359.5 becomes 360).
  - Grid threshold, radius 70, no other zone: a move of exactly 4 px snaps (204 becomes 200);
    4.5 px leaves the axis untouched (204.5 stays). This reaches the statement that is
    uncovered today.
  - Nothing in reach on one axis with a zone elsewhere, radius 70, other zone at (500, 500),
    dragged at (204.5, 204): the result is (204.5, 200) with a zero guide, so a guide that is
    not held cannot leak into the result.
  - Grid tie, radius 35: 202.5 becomes 205 (the edges, 2.5 px below a line, win over the
    centre, 2.5 px above one).
  - A zone guide in reach wins over a nearer grid line (356 becomes 350, not 355).
  - Both axes hold a guide in one call, at different coordinates: radius 38, other zone at
    (350, 100), dragged at (353, 103), result (350, 100) on guides (312, 62).
  - The dragged zone's own entry in `positions` does not attract it; a nil map snaps to the
    grid only.
  - Same line from two snap points, radius 16, other zone at x = 308, dragged at x = 300:
    the leading edge wins, result x = 308 on guide 292.
- [x] Add the cross-zone tie test: zones at (300, 100) and (308, 500), radius 35, dragged at
      (304, 0); two maps built in opposite insertion orders, 250 calls on each; the set of
      distinct results must be exactly one: x = 300 on guide 265. **This test is expected to
      fail on the code at HEAD** (map iteration is randomised; the earlier measurement saw the
      minority order in 10.8% of calls); run it there and record the observed output.
- [x] Append `BenchmarkZoneEditorGeometryService_SnapPosition` to `zoneEditorGraph_test.go`:
      cases with 2, 8 and 32 other zones on fixed positions, the service built with
      `connection_editor.NewZoneEditorGeometryService`, `b.ReportAllocs()`, a `require` on the
      result after the loop. Record allocs/op and B/op at HEAD.

### Verification Plan

- `go test ./test/unit/internal/services/connection_editor/zoneEditorGeometryService/... -count=1`:
  every new test passes on the HEAD code except the cross-zone tie test, which fails showing
  two distinct results.
- Coverage of `zoneEditorGeometryService.go` at HEAD with the new tests: 68 / 68.
- The benchmark at HEAD reports 2, 6 and 10 allocs/op.

### Phase Summary

Done 2026-12-23. `snapPosition_test.go` gained three tests (the per-axis alignment table with
10 cases, the hold-rule table with 12 cases, the every-call test with 3 cases) and two helpers;
`common_test.go` three radius constants. Results on the HEAD production code:

- Every new case passed except the tie test, which failed with two distinct results (x = 300
  on guide 265 and x = 308 on guide 273), as expected.
- `zoneEditorGeometryService.go`: 68 / 68 statements covered (67 before).
- Benchmark at HEAD: 2 allocs and 128 B per call with 2 other zones, 6 and 896 B with 8, 10
  and 3968 B with 32.

One change against the plan, found by the Phase 3 mutation run: the tie test was first written
for the X axis only, and a tie on Y settled by the X coordinate survived. The test now runs
per axis, and the zone with the lower guide sits higher on the other axis. Proof against the
old code, repeated with the final test file laid over an export of HEAD (field names mapped
back to the old result shape): 59 result lines pass, 3 fail, which are the two tie cases and
their parent test. The third every-call case (a nearer higher guide against a farther lower
one) passes on the old code, as it should: the old code had one answer there.

Two cases came out of the implementation review: the centre against the trailing edge on one
guide line, and the nearer higher guide, which lives in the every-call test because a wrong
rule there only shows for one of the two map orders.

## Phase 2: `Vec2.Round`

Status: Complete

- [x] Add `Round()` to `vec2.go` after `Clamp`.
- [x] `round_test.go`: fractions round to the nearest integer per component; halves round
      away from zero, positive and negative; an integral vector is returned unchanged by bit
      pattern (`test_helpers.PositionBits`), `-0` included; signed and unsigned integer vectors
      beyond 2^53, the extremes of `int64` and `uint64` included, are returned unchanged.

### Verification Plan

- `go test ./test/unit/internal/helpers/data/vec2/... -count=1` passes; `go build ./...`.
- Mutations, each restored: `math.Round` becomes `math.Floor` in one component (the positive
  half test fails); the integer check is removed (the 2^53 test fails).
- `go build -gcflags=-m` on the package: `Round` inlines.

### Phase Summary

Done 2026-12-23. `Round()` added, integer vectors returned unchanged. Eight tests in
`round_test.go`: fractions, positive halves, negative halves, whole values with `-0` by bit
pattern, `float32`, `int64` beyond 2^53, both `int64` extremes, `uint64` with the maximum.
Mutations killed: `Floor` on X, `Floor` on Y, `Ceil` on Y, the integer check removed.

The owner's `IsIntegerType` (see **As built** above) has its own folder,
`test/unit/internal/helpers/data/numericInterface/isIntegerType_test.go`: signed integers,
unsigned integers, floats, a named integer type. Both ways of breaking it are killed (always
true, always false).

`Vec2[float64].Round` and `IsIntegerType` are inlinable, but the compiler does not inline
`Round` at its one call site in `nearestGridLine`: three calls per snap. The prototype
behaved the same; the benchmark below includes them.

## Phase 3: Rework the pass (result shape unchanged)

Status: Complete

- [x] Replace the body of `SnapPosition` and the two helpers by the target design, still
      filling `GuideX` / `GuideY`, so the tests of Phase 1 run unmodified.
- [x] Remove `otherZoneGuides`, `snapAxis` and the three inline comments.
- [x] Scratch comparison: the ordered copy of the HEAD code (`oldSnapOrdered`, proven equal to
      HEAD while HEAD was in place) is the expected side and the reworked service the actual
      side, in all three comparisons. Add the inputs the first runs left out: radius zero,
      negative and denormal, a nil map, a map holding only the dragged zone. The lowest-guide
      check fails instead of logging.
- [x] Mutation checks, one at a time, each restored afterwards. Each must fail at least one
      unit test:
  1. `guide < bestGuide` becomes `guide > bestGuide`.
  2. The tie clause of `isNearerGuide` is removed.
  3. `<= zoneSnapThresholdPx` becomes `<`.
  4. `<= gridSnapThresholdPx` becomes `<`.
  5. `candidate.X` and `candidate.Y` are swapped, in the X comparison and separately in the
     Y comparison.
  6. The `continue` for the dragged zone is removed.
  7. The snap points are returned in reverse order.
  8. `resolveAxis` tests the grid before the guide.
  9. `resolveAxis` returns the nearest guide for an axis that holds none.
  10. `.Round()` is dropped from `nearestGridLine`.
  11. `<` becomes `>` in `nearestGridLine`.

### Verification Plan

- The unit tests of Phase 1 pass unmodified, the cross-zone tie test included.
- Scratch comparison: 2,000,000 continuous and 2,000,000 one-zone lattice inputs identical to
  HEAD in every bit; 300,000 several-zone lattice inputs satisfy the three properties of the
  **Design check**.
- The benchmark reports 0 allocs/op and 0 B/op in all three cases.
- `go build ./...`, `go vet ./...`, lint on the touched files: clean.
- All eleven mutations are killed; the tree is back to the reworked code (`gofmt -l` empty,
  tests green).

### Phase Summary

Done 2026-12-23. The pass is the target design, character for character.

- Unit tests of Phase 1: 60 cases pass, the tie test included.
- Service against the ordered copy of the HEAD code: 2,000,000 continuous inputs and
  2,000,000 one-zone lattice inputs identical in every bit; 300,000 several-zone lattice
  inputs: the 287,999 where HEAD has one answer give that answer; in the 12,001 where HEAD
  depends on the order, each axis gives an answer HEAD can give for that axis, on the lowest
  guide, the same on every repeat. The two axes together need not be one of HEAD's answers:
  HEAD settled both axes with one zone order, the new code settles each by the rule; 600 degenerate inputs (radius zero, negative, denormal, huge, infinite, NaN; nil
  map, empty map, map with only the dragged zone) identical in every bit.
- Mutations: 26 variants covering the eleven of this plan and eight more (a missing leading
  edge, a missing trailing edge, an exclusive radius guard, a guide move not applied, a grid
  move not applied, the snap points ordered leading, trailing, centre, a lower guide winning
  whatever the distance, a lower guide winning within 5 px of the best). All 26 are killed by
  the final tests. Three survived on the way and each led to a better test: the Y comparison
  reading the candidate's X in the tie-break (the tie test became per axis), and the two
  lower-guide rules (the every-call case). The file was restored byte for byte after each
  (hash compared). One batch run reported a broken build for 18 mutations in a row and was
  clean when repeated; the cause was not found.
- Benchmark: 0 allocs and 0 B per call in all three cases. Timing, informational, binaries
  compiled once, pinned to the performance cores, four interleaved rounds, fastest sample:
  158, 436 and 1460 ns against 257, 967 and 3585 ns at HEAD.

## Phase 4: Reshape the result

Status: Complete

- [x] `ZoneEditorSnapResult`: `Guide Position` replaces `GuideX` / `GuideY`; doc comment.
- [x] `SnapPosition` assigns `result.Guide.X` / `.Y`.
- [x] `zoneEditorSnapState`: `lastSnap`; `snapDraggedPosition` and `drawSnapGuides` as in the
      target design.
- [x] `SnapGuides()` in the dialog's test export and in `IZoneEditorDialog`.
- [x] Unit tests: `GuideX: v` becomes `Guide: data.NewVec2(v, 0.0)` and so on; the two
      `InDelta` assertions on `result.GuideX` / `GuideY` read `result.Guide.X` / `.Y`.
- [x] GUI tests: the two `SnapGuides()` call sites, plus two new tests in
      `zoneEditorDialog_integration_test.go`: the dialog reports the held line itself
      (`Guide` equals (0, 312) for the triangle fixture), and a snap with snapping switched
      off after a guide was held reports no guide.
- [x] The rendered-pixel test the owner chose:
      `TestWhenGuidesAreHeld_TheOverlayDrawsALineAtEachOfThem`, three cases (both guides, the
      vertical one only, the horizontal one only). It rasterizes the dialog through a headless
      GPU window with no guide held and with the guides of the case held, and requires the
      pixels that changed to be exactly a full-height column at the vertical guide and a
      full-width row at the horizontal one. In the first case the guides sit at different
      coordinates (475 and 93 on a 637 px canvas). The canvas origin inside the frame is
      measured without the overlay: a click in Add zone mode places a zone at the clicked spot
      in canvas coordinates.
- [x] The interface doc sentence.

### Verification Plan

- `go build ./...`; `go vet ./...`; `go vet -tags=integration_test,gui ./...`.
- Unit suite, `go test -tags=integration_test ./test/integration/... -count=1`,
  `go test -tags='integration_test,gui' ./test/integration/gui/... -count=1`: green, no
  `.failure` file, no golden touched.
- Scratch comparison rerun with every reference to the old field names adapted
  (`fromService` and the probe test, since Go compiles the whole package): same counts as
  Phase 3.
- Mutation: `snapDraggedPosition` no longer resets `lastSnap`: the new switched-off GUI test
  fails; restore.

### Phase Summary

Done 2026-12-23. All seven production files and the interface sentence are as designed.

- The scratch comparison, rerun with the old field names adapted, gives the same four counts
  as in Phase 3.
- **The GPU does not rasterize one state twice alike.** Two frames of an unchanged dialog
  differed in about 5,000 pixels by a level or two per channel (largest drift over eight
  frames: 7). The pixel test therefore counts a pixel as changed only above 20 levels; a guide
  line moves every pixel under it by at least 52. The final test passed five runs in a row.
- GUI mutations in `zoneEditorSnap.go`, all killed: `lastSnap` not reset (by the
  switched-off test); the vertical line drawn at `Guide.Y`; the horizontal line drawn at
  `Guide.X`; the vertical line gated by `HasGuideY`; the horizontal line gated by
  `HasGuideX`; the whole overlay one pixel right and down; the vertical line two pixels wide;
  the horizontal line three pixels short (all seven by the pixel test).
- The pixel test is not parallel: it opens a headless GPU window, as the window-driving tests
  do.

## Phase 5: Gate, review, records

Status: Complete

- [x] Full gate (`.agent/memories/tools/gate.ps1`), compared with the baseline below.
- [x] Independent implementation review on `gpt-6.3-astra`; apply what it finds; rerun what
      the changes touch.
- [x] Records: rewrite [session-carry-forward.md](../session-carry-forward.md); in the
      [review](../backlog/review-gpt-6-astra-09-07.md) add the resolution to the "Free-form
      suggestions" disposition that names the `Vec3` comments; update the gitignored notes
      (`settled-decisions.md`, `tooling-and-shell.md` coverage figure).
- [ ] Delete the scratch under `.agent/memories/snap-rework` once the owner has committed (open by design: it waits for the commit).

### Verification Plan

Baseline, 2026-12-23, HEAD `3135ea49`, Windows/amd64, Go 1.27.5, golangci-lint 2.14.0, all
green: unit coverage **6309 / 8617 statements in 72 packages (73.2157%), 2308 uncovered**;
`go test ./test/... -count=1`, integration and GUI suites exit 0 with no `.failure` file;
test-layout check passed; lint 0 issues; `wire diff` silent; `gofmt -l` empty;
`go mod tidy -diff` exit 0 in both modules.

- Every step exits 0. The covered fraction does not drop and the uncovered count does not
  rise; both are reported as exact numbers. `zoneEditorGeometryService.go` and `vec2.go` are
  fully covered.
- `go run ./cmd/testlayoutcheck .` passes; nothing staged.
- Not verifiable here: native Linux, Steam Deck, the race detector. The change is pure Go
  arithmetic with no platform code.

### Phase Summary

Done 2026-12-23, on the final tree (the owner's `IsIntegerType` edit and every post-review
test change included), Windows/amd64, Go 1.27.5, golangci-lint 2.14.0.

| Step | Baseline (`3135ea49`) | Final tree |
| --- | --- | --- |
| `go build ./...`, `go vet ./...` | exit 0 | exit 0 |
| Unit suite with coverage | 6309 / 8617 statements, 72 packages, 2308 uncovered | **6316 / 8618 (73.2885%)**, 72 packages, **2302 uncovered** |
| `go test ./test/... -count=1` | exit 0 | exit 0 |
| Integration suite | exit 0 | exit 0 |
| GUI suite | exit 0, no `.failure` file | exit 0, no `.failure` file, no golden touched |
| Test-layout check, `wire diff`, `gofmt -l`, `go mod tidy -diff` (both modules) | clean | clean |
| `golangci-lint run ./...` | 0 issues | 0 issues |

- Per file: `zoneEditorGeometryService.go` 68 / 68 (67 / 68 before), `vec2.go` 45 / 45,
  `numericInterface.go` 1 / 1. `zoneEditorSnap.go` is Gio code and counts as uncovered in the
  unit profile before and after (0 / 33); the GUI suite exercises it.
- The integration, GUI and tidy rows are from the full gate run on the tree just before the
  `IsIntegerType` test file was added; build, vet, the unit suite with coverage, the untagged
  suite, the layout check, lint and `gofmt` were repeated after it.
- CI lints without build tags, so it does not see the tagged files. Linted here with the tags
  on: the touched tagged files carry exactly the findings they carry at HEAD (7, 38 and 8, all
  `funcorder` and `godot` patterns that predate this work); nothing new.
- One `golines` finding of the first gate (a 121-character test line) was wrapped by hand.
- Records written: the carry-forward, the review document (the disposition of the `Vec3`
  comments and the Batch P sentence that called the snap functions deferred), the gitignored
  notes. The scratch under `.agent/memories/snap-rework` stays until the owner has committed.

## Final Recap

The drag snap of the zone editor is rewritten for reading. `SnapPosition` takes the dragged
zone's three snap points, finds the nearest guide of another zone and the nearest grid line
for both axes at once, and settles each axis with one small rule: a guide within 9 px wins,
else a grid line within 4 px, else the axis stays. `otherZoneGuides`, `snapAxis`, the float
offset array, both guide slices and the `Vec3` comments are gone.

What changed for a user: nothing, except in one situation. When two zones offered equally near
guides, the old code held whichever the map handed out first, so the same drag could land in
two places. It now always holds the lower guide. Of 4,300,600 inputs compared, degenerate
radii and empty maps included, the old code had a single answer for 4,288,599, and the new
code returns the same bits for every one of them.

What changed in the code around it: `ZoneEditorSnapResult` carries one `Guide` position
instead of `GuideX` and `GuideY`; the dialog keeps the last result in one field instead of
copying it into four; `Vec2` gained `Round()` and the package `IsIntegerType` (the owner's
extraction).

Cost: 0 allocations per snap instead of 2 to 10, and less time in every measured case.

Tests: the snap's unit tests went from 9 loose assertions to exact whole-result expectations
(25 new cases), among them the first test of the "nothing in reach" branch and a test that
calls the snap 500 times over two map orders. 26 mutations of the pass, 8 of the dialog code
and 6 of the helpers are all killed. The guide lines as drawn are checked by rendered pixels
for the first time. A benchmark for the snap is committed with the others.

Two reviews on `gpt-6.3-astra` (plan, implementation), both "approve with changes", every
change applied. Nothing is staged or committed.

## Deployment Plan

1. **Owner:** review the working tree. A quick look in the application: snap on, drag a zone
   next to another one; green lines appear through the edge or centre it holds, on one axis or
   both, and vanish on release.
2. **Owner:** commit. Nothing else is needed: no generator version bump, no hash re-record, no
   golden update, no Wire regeneration. The assistant never stages or commits.
3. **On the pull request:** the usual jobs. No platform code changed.
4. **After the commit:** delete `.agent/memories/snap-rework` and this plan.
