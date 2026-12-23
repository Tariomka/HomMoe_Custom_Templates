# Batch P: Vec2 audit (review §4.1, owner request O20)

Replace handwritten vector arithmetic in permitted production code with equivalent
`data.Vec2` operations, add the six vector methods the owner approved, and prove that no
number changed. Behaviour, generator output, previews and PNG pixels stay exactly as they are.

## For Future Agents

As work proceeds: mark checkboxes `- [x]` as items complete; when a phase is done, set its
status to `Complete` and write its **Phase Summary** (what was done, key decisions, anything
needed to continue with zero context); run the phase's **Verification Plan** and record the
result before moving on. When all phases are done, fill in **Final Recap** and
**Deployment Plan**.

Read [AGENTS.md](../../AGENTS.md) first. The rules that bite in this batch:

- Never stage, unstage, commit, push, stash, switch branches or touch worktrees. The owner
  works on branch `AD/vector_arithmetics` (HEAD `2f10f647` when this plan was written).
- Never edit `data/`, `internal/entities/template_entity/`, `internal/registry/` or
  `internal/composition/wire_gen.go`.
- No bulk rewrite. Every edit goes through the edit tools on an explicit file.
- No golden, hash or PNG expectation is re-recorded in this batch. If one moves, the edit that
  moved it is wrong: revert that edit and record the site under **Exclusions**.
- Scratch lives in the gitignored `.agent/memories/batch-p/` and is deleted once the owner has
  committed the batch. Reusable tools are in `.agent/memories/tools/` (`gate.ps1`,
  `coverage-summary.ps1`, `manifest/`). The NaN, fused multiply-add and inlining claims of the
  plan review were confirmed with a throwaway probe program (deleted since).

## Scope agreed with the owner (2026-12-22)

| Decision | Answer |
| --- | --- |
| Packages | `internal/` and `app/gui`, but in `app/gui` only values of type `data.Vec2`. `image.Point`, `f32.Point` and layout-constraint math stay as they are. |
| Equivalence bar | Bit-identical, no tolerance. See **Equivalence contract** for the exact wording the owner accepted. |
| New methods | `Angle`, `Vec2FromPolar`, `Min`, `Max`, `Clamp`, `ChebyshevLength`. |
| Bounds and signed zero | Accepted: both bounds functions use `Min`/`Max` built on builtin `min`/`max`. |
| NaN | Accepted: bit-identical for every input that produces no NaN; NaN is unreachable on these paths. |
| `canvasMetrics` | `cx` and `cy` become one `center` field, the `center()` method goes. |
| Rasterizer | The dashed-line length (A3) and the per-pixel asset sampling (A11) are both in. A11 stays only if the raster benchmark shows no regression; otherwise it is reverted and recorded. |
| Edge label point | Goes through `helpers.GetVectorOnQuadraticBezierCurve` at `t = 0.5`. |
| Benchmark for the asset loop | Committed: zone cases are added to [preview_raster_test.go](../../test/performance/preview_raster_test.go). |
| Performance gate | Allocs/op unchanged on every benchmark case, ns/op within run-to-run noise. B/op is reported and any rise explained. The `Random*` layout cases are informational; fixed scatter fixtures gate in their place. |
| Sites found in plan review | A14, A15 and B14: all three included. |
| Process | One plan, all phases end to end, one owner review at the end (as Batch O). Plan and implementation reviews on `gpt-6.3-astra`. |

**Approval.** Two plan-review rounds on `gpt-6.3-astra` (REJECT, then APPROVE WITH CHANGES,
all changes applied). The owner approved this plan on 2026-12-22.

**Owner follow-up, not part of this plan.** Once this batch is finished and reviewable, remind
the owner of the separate rework he wants on this same branch in
[zoneEditorGeometryService.go](../../internal/services/connection_editor/zoneEditorGeometryService.go):
`otherZoneGuides` returns `models.Positions`, `offsets` becomes a `Vec3` aliased the way
`models.Position` aliases `Vec2` (or an equivalent), and the arithmetic of the service is made
more readable. That work gets its own question round and plan. Nothing in this plan touches
`SnapPosition`, `snapAxis` or `otherZoneGuides`.

## Equivalence contract

Every replacement returns the same bits as the code it replaces **for every input that
produces no NaN in the old code, neither as an input nor as an intermediate value**, on the
targets the project ships: `windows/amd64` and `linux/amd64` built with the default
`GOAMD64=v1` (the release workflow sets no `GOAMD64`). Infinities are inside the contract as
long as the old code turns them into no NaN. A NaN that the new code produces where the old
code produced none is always a failure.

Three things sit outside that sentence. All three were measured with the probe program and
shown to the owner:

- **NaN.** `math.Max(NaN, 0.001)` returns `0x7ff8000000000001`, builtin `max` returns
  `0x7ff8624dd2f1a9fd`; `math.Max(+Inf, NaN)` is `+Inf`, the builtin gives NaN; a comparison
  loop skips a NaN position where `Min`/`Max` spread it. Affected rows: A10 (span floor), B10,
  B11, B12. Real templates give no NaN: JSON cannot hold one, pointer positions are finite
  `float32`, and normalized positions stay near `[0, 1]`. A hand-edited file with coordinates
  near the float64 limit could overflow a sum and reach one; that input is outside the
  contract. Accepted by the owner.
- **Signed zero in B10.** `if position.X < minPos.X` keeps `+0` when it meets `-0`; builtin
  `min` returns `-0`. The values feed `(min+max)/2`, a subtraction and a scale, and for a
  positive canvas side the result is the same canvas coordinate either way. Accepted by the
  owner.
- **Fused multiply-add.** With `GOAMD64=v3` (and on arm64) the compiler may fuse `a + b*c`
  into one rounding. `0.5 + (-1+2^-27)*(0.5+2^-28)` is `0` at `v1` and `2^-55` at `v3` when the
  product is inline, and `0` on both when the product sits behind a call. Moving a product
  into `Vec2FromPolar` (which does not inline) can therefore change the last bit on those
  targets. They are not built or shipped, the generator hash fixture is recorded at `v1`, and
  nothing is claimed for them.

## New API in [vec2.go](../../internal/helpers/data/vec2.go)

Signatures and bodies are fixed here because the equivalence arguments depend on them.

| Method | Body | Notes |
| --- | --- | --- |
| `(Vec2[T]) Angle() float64` | `math.Atan2(float64(this.Y), float64(this.X))` | Radians. Follows `math.Atan2` in every special case, signed zeros included (`(+0, +0)` is 0, `(-0, +0)` in X, Y order is pi). |
| `Vec2FromPolar(angle, radius float64) Vec2[float64]` | `NewVec2(math.Cos(angle)*radius, math.Sin(angle)*radius)` | Plain function, not generic. Callers add their own centre. |
| `(Vec2[T]) Min(other Vec2[T]) Vec2[T]` | `min` per component | Builtin `min`. |
| `(Vec2[T]) Max(other Vec2[T]) Vec2[T]` | `max` per component | Builtin `max`. |
| `(Vec2[T]) Clamp(lowest, highest T) Vec2[T]` | `min(max(component, lowest), highest)` per component | One pair of scalar bounds for both components, which is what all three callers need. Expects `lowest <= highest`. |
| `(Vec2[T]) ChebyshevLength() float64` | `max(math.Abs(float64(this.X)), math.Abs(float64(this.Y)))` | Builtin `max`. |

All follow the existing shape of the file: value receiver named `this`, mutate and return
where the neighbours do. `Angle`, `Distance` and `ChebyshevLength` convert to `float64` first,
so integer components above 2^53 may be rounded; no caller has such values.

Inlining, measured on the probe: `Angle`, `Min`, `Max`, `Clamp` and `ChebyshevLength` inline
for `float64` and `int`; `Vec2FromPolar` does not (two trigonometric calls exceed the
budget). Its eight call sites run once per zone, never per pixel, so the benchmarks decide.

## Site table

"Exact" means: same IEEE operations in the same order on the same operands, or one
multiplication or addition with its two operands swapped, under the equivalence contract.

### A. Existing methods

| # | File and function | Old | New | Why exact |
| --- | --- | --- | --- | --- |
| A1 | [math.go](../../internal/helpers/math.go) `CalculatePointTowards` | `math.Hypot(delta.X, delta.Y)` | `delta.Distance()` | `Distance` is that call. |
| A2 | [zoneEditorInteractionState.go](../../app/gui/dialogs/zoneEditorInteractionState.go) `zoneDragLeftDeadZone` | `math.Hypot(delta.X, delta.Y)` | `delta.Distance()` | Same. |
| A3 | [previewGeneratorService.go](../../internal/services/preview_service/previewGeneratorService.go) `drawDashedLine` | `math.Hypot(current.X-previous.X, current.Y-previous.Y)` | `currentPoint.Subtract(previousPoint).Distance()` | Same subtractions, same call. |
| A4 | [layoutScatter.go](../../internal/services/preview_service/layoutScatter.go) `nudgeZonesOffEdge` | `data.NewVec2(delta.Y, -delta.X).MultiplyScalar(elenInv)` | `delta.RotateClockwise().MultiplyScalar(elenInv)` | `RotateClockwise` builds that vector. `elenInv` stays. |
| A5 | [geometryHelpers.go](../../internal/services/template_generator/providers/topology/geometryHelpers.go) `nearestIndexInRange` | `deltaX*deltaX + deltaY*deltaY` | `positions[fromIndex].Subtract(positions[i]).SquaredLength()` | Same expression. |
| A6 | [assetFitter.go](../../internal/services/preview_service/assetFitter.go) returned closure | `data.NewVec2(center+(point.X-center)*fit, center+(point.Y-center)*fit)` | `centerPoint.Add(point.Subtract(centerPoint).MultiplyScalar(fit))` with `centerPoint := data.NewVec2[float64](center, center)` | Same three operations per axis. The closure captures 16 more bytes (measured: +16 B/op on the fitted cases, no extra allocation); kept, because one `centerPoint` shared with B12 reads better than two. To be mentioned to the owner. |
| A7 | [zoneEditorDialog.go](../../app/gui/dialogs/zoneEditorDialog.go) `ensureManualPositions` | `new(data.NewVec2(pos.X/float64(this.side), pos.Y/float64(this.side)))` | `new(pos.DivideScalar(float64(this.side)))` | Same divisions. `new(...)` stays, so every zone keeps its own stored position. |
| A8 | [delaunayTriangulation.go](../../internal/helpers/geometry_helpers/delaunayTriangulation.go) `inCircumscribedCircle` | `(deltaB.X-deltaA.X)*(deltaC.Y-deltaA.Y) - (deltaB.Y-deltaA.Y)*(deltaC.X-deltaA.X)` | `deltaB.Subtract(deltaA).CrossProduct(deltaC.Subtract(deltaA))` | `CrossProduct` is `X*other.Y - Y*other.X`. |
| A9a | [layoutGeometry.go](../../internal/services/preview_service/layoutGeometry.go) `fitToCanvas` | `maxPos.X-minPos.X` and `maxPos.Y-minPos.Y`, twice each | one `span := maxPos.Subtract(minPos)`, then `span.X`, `span.Y` | Same subtraction, computed once. |
| A9b | [delaunayTriangulation.go](../../internal/helpers/geometry_helpers/delaunayTriangulation.go) `CreateDelaunayTriangulation` | `max(maximumPosition.X-minimumPosition.X, maximumPosition.Y-minimumPosition.Y) * 10` | `span := maximumPosition.Subtract(minimumPosition)`, `max(span.X, span.Y) * 10` | Same. |
| A10 | [balancedClusterService.go](../../internal/services/template_generator/providers/topology/tournament_variant/balancedClusterService.go) `createPositions` | `spanX`, `spanY` through `math.Max(..., 0.001)`; per axis `xCenter+xSign*(position.X-(min.X+max.X)/2.0)*scale` | `span := maximumPosition.Subtract(minimumPosition).Max(data.NewVec2(0.001, 0.001))`; `boundsCenter := minimumPosition.Add(maximumPosition).DivideScalar(2.0)`; `mirror := data.NewVec2(xSign, ySign)`; `center.Add(position.Subtract(boundsCenter).MultiplyComponent(mirror).MultiplyScalar(scale))` | `xSign*d*scale` parses as `(xSign*d)*scale`; the new form is `(d*xSign)*scale`, one swapped multiplication. `boundsCenter` is the same sum and division, now computed once. The `scale` line keeps its scalar form on `span.X`, `span.Y`. NaN contract applies to the span floor. |
| A11 | [assetProvider.go](../../internal/services/asset_provider/assetProvider.go) `drawAsset`, `calculateBilinearInterpolation` | see **A11 in detail** | see **A11 in detail** | Conditional on the raster benchmark. |
| A12 | [layoutGeometry.go](../../internal/services/preview_service/layoutGeometry.go) `canvasMetrics` | fields `cx`, `cy`, method `center()` | field `center data.Vec2[float64]` set to `data.NewVec2(side/2.0, side/2.0)` | Same two values. The owner's comment on the fields is removed with them. Done together with B6 and B7 so no half-converted line exists in between. |
| A13 | [zoneEditorGeometryService.go](../../internal/services/connection_editor/zoneEditorGeometryService.go) `buildEdges` | `Start*0.25 + Control*0.5 + End*0.25` | `helpers.GetVectorOnQuadraticBezierCurve(curve.Start, curve.Control, curve.End, 0.5)` | With `t = 0.5` the helper's weights are `0.5*0.5 = 0.25`, `2*0.5*0.5 = 0.5`, `0.25`, all exact, added in the same order. |
| A14 | [zoneEditorService.go](../../internal/services/connection_editor/zoneEditorService.go) `FindOpenPosition` | `data.NewVec2(0.1+0.8*float64(col)/float64(gridSteps-1), 0.1+0.8*float64(row)/float64(gridSteps-1))` | `gridOrigin.Add(data.NewVec2(float64(col), float64(row)).MultiplyScalar(0.8).DivideScalar(float64(gridSteps-1)))` with `gridOrigin := data.NewVec2(0.1, 0.1)` | Old parses as `0.1 + ((0.8*col)/6)`; new is `0.1 + ((col*0.8)/6)`. No reciprocal is precomputed. |
| A15 | [assetProvider.go](../../internal/services/asset_provider/assetProvider.go) `DrawBackground` | `data.NewVec2(float64(backgroundBounds.Dx())/float64(canvasBounds.Dx()), float64(backgroundBounds.Dy())/float64(canvasBounds.Dy()))` | `data.Vec2FromPoint[float64](backgroundBounds.Size()).DivideComponent(data.Vec2FromPoint[float64](canvasBounds.Size()))` | `Size()` is `(Dx, Dy)`; same two divisions. Outside the pixel loop. |

#### A11 in detail

`assetCenter` is an untyped integer constant (48), so the vector form needs
`assetOrigin := data.NewVec2[float64](assetCenter, assetCenter)`.

| Sub-site | Old | New |
| --- | --- | --- |
| a. top-left | `left := int(center.X - assetCenter*scale)`, `top := int(center.Y - assetCenter*scale)` | `topLeft := center.Subtract(assetOrigin.MultiplyScalar(scale)).ToPoint()` (`ToPoint` truncates with `int()`, as before) |
| b. sample position | `data.NewVec2((float64(x)-center.X)/scale+assetCenter, (float64(y)-center.Y)/scale+assetCenter)` | `data.NewVec2(float64(x), float64(y)).Subtract(center).DivideScalar(scale).Add(assetOrigin)` |
| c. bounds check | `image.Pt(pixel.X, pixel.Y).In(asset.Bounds())` | `pixel.ToPoint().In(asset.Bounds())` |
| d. fractional offset | `data.NewVec2(position.X-float64(cornerPixel.X), position.Y-float64(cornerPixel.Y))` | `position.Subtract(cornerPixel.Transform[float64]())` |
| e. neighbour pixels | `data.NewVec2(cornerPixel.X+1, cornerPixel.Y)` and the two others | `cornerPixel.Add(data.NewVec2(1, 0))`, `Add(data.NewVec2(0, 1))`, `Add(data.NewVec2(1, 1))` (integer, exact) |

Unchanged on purpose: `cornerPixel := position.Transform[int]()` (truncation toward zero, so
`-0.25` still gives corner 0 and offset `-0.25`), the width and height lines (two unrelated
truncations plus a constant read better as scalars), `image.Rect(...)` (its canonicalisation
is kept), the four tap weights and the `Vec4` colour accumulation.

### B. New methods

| # | File and function | Old | New | Why exact |
| --- | --- | --- | --- | --- |
| B1 | [layoutGeometry.go](../../internal/services/preview_service/layoutGeometry.go) `positionAngle` | `math.Atan2(position.Y-rawCenter.Y, position.X-rawCenter.X)` | `z.GeneratorPosition.Subtract(rawCenter).Angle()` | Same subtractions, same call. |
| B2 | [balancedClusterService.go](../../internal/services/template_generator/providers/topology/tournament_variant/balancedClusterService.go) `sortTiersByAngle` (three sites) | `math.Atan2(p.Y-0.5, p.X-0.5)` | `p.Subtract(center).Angle()` with `center := data.NewVec2(0.5, 0.5)` | Same. |
| B3 | [geometryHelpers.go](../../internal/services/template_generator/providers/topology/geometryHelpers.go) `circlePoint` | `layoutCenter+math.Cos(angle)*radius` per axis | `data.NewVec2(layoutCenter, layoutCenter).Add(data.Vec2FromPolar(angle, radius))` | Same product, same sum. |
| B4 | [geometricTopology.go](../../internal/services/template_generator/providers/topology/geometricTopology.go) `buildPetal` | local closure `createPosition`, a copy of `circlePoint`; `data.NewVec2(layoutCenter, layoutCenter)` | calls `circlePoint`; the centre literal stays | Identical body. |
| B5 | [geometricHubLayout.go](../../internal/services/template_generator/providers/topology/geometricHubLayout.go) `computeInteriorPositions` | `center.X+geometry.interiorCircumradius*math.Cos(vertexAngle)` per axis | `center.Add(data.Vec2FromPolar(vertexAngle, geometry.interiorCircumradius))` | One swapped multiplication. |
| B6 | [layoutRingHub.go](../../internal/services/preview_service/layoutRingHub.go) `layoutRingOrHub`, `layoutMultiHub` (three sites) | `metrics.cx + math.Cos(angle)*ring` per axis, `hx`/`hy` scalars | `metrics.center.Add(data.Vec2FromPolar(angle, ring))`; one `hubCenter` vector that starts as `metrics.center` | Same. |
| B7 | [layoutBalancedRings.go](../../internal/services/preview_service/layoutBalancedRings.go) `placeRings` | same pattern | `metrics.center.Add(data.Vec2FromPolar(angle, canvasRadius))` | Same. |
| B8 | [positionLayoutService.go](../../internal/services/template_generator/providers/topology/position_layout/positionLayoutService.go) `CreatePositionsFromPlans` | `max(0.05, min(0.95, 0.5+math.Cos(angle+jitter)*radius))` per axis | `data.NewVec2(0.5, 0.5).Add(data.Vec2FromPolar(angle+jitter, radius)).Clamp(0.05, 0.95)` | `max(lo, min(hi, v))` and `min(max(v, lo), hi)` agree for every non-NaN `v` when `lo <= hi`. The clamp never activates here: the largest radius is 0.38, so values stay in `[0.12, 0.88]`. |
| B9 | [positionBounds.go](../../internal/helpers/geometry_helpers/positionBounds.go) `GetPositionBounds` | four builtin `min`/`max` lines | `minimumPosition.Min(position)`, `maximumPosition.Max(position)` | Same builtins, so exact even for NaN. |
| B10 | [layoutGeometry.go](../../internal/services/preview_service/layoutGeometry.go) `getMinMaxPositions` | four `if <` / `if >` blocks | `minPos.Min(position)`, `maxPos.Max(position)`; the empty-slice guard stays | Signed-zero and NaN contract apply. |
| B11 | [zoneEditorCanvas.go](../../app/gui/dialogs/zoneEditorCanvas.go) `moveDraggedZone`, [zoneEditorDialog.go](../../app/gui/dialogs/zoneEditorDialog.go) `addZoneAt` | `math.Min(math.Max(pos.X/float64(this.side), 0.04), 0.96)` per axis, then `new(data.NewVec2(x, y))` | `new(pos.DivideScalar(float64(this.side)).Clamp(0.04, 0.96))` | Same division. NaN contract applies. `new(...)` stays. |
| B12 | [assetFitter.go](../../internal/services/preview_service/assetFitter.go) `newAssetFitter` | `math.Max(math.Abs(zone.Center.X-center), math.Abs(zone.Center.Y-center))` | `zone.Center.Subtract(centerPoint).ChebyshevLength()` | NaN contract applies. |
| B13 | [previewGeneratorService.go](../../internal/services/preview_service/previewGeneratorService.go) `drawLine` | `max(math.Abs(delta.X), math.Abs(delta.Y))` | `delta.ChebyshevLength()` | Same expression, same builtin. |
| B14 | [geoHubGeometry.go](../../internal/services/template_generator/providers/topology/geoHubGeometry.go) `newHexagonCapGeometry` | `math.Hypot(cornerX, vertexY)`, `math.Hypot(stableX, vertexY)`, `math.Atan2(vertexY, stableX)` | `cornerVertex := data.NewVec2(cornerX, vertexY)`, `stableVertex := data.NewVec2(stableX, vertexY)`; `cornerVertex.Distance()`, `stableVertex.Distance()`, `stableVertex.Angle()` | Same three calls. `evenChainCircumradius` keeps its scalar parameters. |

Count for the harness: 39 sites (the 15 A rows give 20, since A9 counts twice and A11 has five
sub-sites; the 14 B rows give 19, with B2 three sites, B6 three, B11 two). Sites that share
one expression share one check, which leaves 32 distinct expressions.

### Exclusions (justified, no edit)

- [connectionCurveLayout.go](../../internal/models/preview/connectionCurveLayout.go): already
  vectorised; it is the settled single source of curves.
- `Vec2[int]` as an index pair (triangulation edges, `models.ConnectionIndexes`, `pairBuilder`,
  sort comparators): identifiers, not arithmetic.
- `SnapPosition`, `snapAxis`, `otherZoneGuides`: per-axis by design; reserved for the owner's
  follow-up above.
- `squarePerimeterPoint`, `evenChainCircumradius` and the rest of `geoHubGeometry.go` besides
  B14, the 3x3 determinant in `inCircumscribedCircle`: scalar or piecewise math without vector
  operands.
- The three super-triangle points in `CreateDelaunayTriangulation`: the third would need
  `minimumPosition.X + 0`, which turns `-0` into `+0`, and a partial conversion reads worse.
  The plan reviewer agreed.
- The `scale` line in `createPositions`: a minimum over two unrelated ratios.
- Width and height in `drawAsset` (see A11).
- `elenInv` in `nudgeZonesOffEdge`: the only place where a tolerance would unlock a cleaner
  form (`delta.RotateClockwise().DivideScalar(delta.Distance())`). `Hypot` against `Sqrt` and
  division against multiplication by an inverse differ in the last bit. The owner chose to
  keep it bit-identical.
- `image.Point`, `f32.Point` and layout-constraint math in `app/gui` (brush and selection
  rectangles, preview canvas centring, dialog host, snap grid dots); the `Vec4` colour
  accumulation; random positions in `randomTopology.go`.
- Protected trees (`data/`, `internal/entities/**`, `internal/registry/**`) and generated Wire.

**Standing rule for every site:** the approved scope is "equivalent and clearer". If a
replacement turns out harder to read once written, leave the old form and add the site to this
list with the reason.

## Proof method

The proof has four independent legs. The first two are scratch and exist only for this batch;
the last two stay in the repository.

1. **Public-API snapshot** (`.agent/memories/batch-p/snapshot/main.go`). A program that calls
   the affected production code through public entry points with fixed, seeded inputs and
   writes every resulting float as hexadecimal bits and every canvas as a SHA-256 of its
   pixels. It is run on the untouched tree in Phase 1 and again after every later phase; the
   two text files must be byte-identical. It covers:
   - `PreviewLayoutService.BuildPreviewLayout` (positions, radius, curves) for every
     catalogue topology over several player and neutral counts, for hand-built templates that
     force each renderer (manual positions, balanced rings, fixed, scatter from a seeded local
     generator including a zone lying exactly on a connection line and coincident zones, ring,
     ring with hub, multi-hub), and for the degenerate shapes (one zone, all zones on one axis);
   - `GeneratorPosition` of every zone from `Generate()` for each deterministic topology
     (Square, Geometric, Cross, Fractal, Geometric Hub, Circles, Tournament);
   - `CreatePreviewImage` over fixture layouts with fractional zone centres, zones at the
     border (active fitter), a scale below and above 1, player and neutral zones, portal,
     direct and arena connections;
   - `GetPositionBounds`, `CreateDelaunayTriangulation`, `CalculatePointTowards`,
     `FindOpenPosition`, `BuildGeometry` (edge `MidPoint`), `CreatePositionsFromPlans`.
   Serialization is deterministic: map keys are sorted, cases run in a fixed order, and
   generation runs with random portals off. Random topology geometry is not reproducible
   between runs and the generator hash guard pins only its zone content, so Random is covered
   through seeded fixtures of its parts (triangulation, scatter layout, missing-connection
   search).
2. **Differential harness** (`.agent/memories/batch-p/diff/main.go`), for what the snapshot
   cannot reach (the three GUI sites) and for inputs no fixture produces. For each of the 32
   distinct expressions it holds the old expression copied verbatim and the new one written with the real
   `data` package methods, and compares `math.Float64bits` (integers and rectangles directly
   for A11). Inputs: at least one million seeded random values per check, plus a fixed list
   given as raw bits: both signed zeros, subnormals, the largest and smallest finite values,
   both infinities, adjacent representable values around each site's constants (0.04, 0.96,
   0.05, 0.95, 0.001, 0.5), cancelling operands, axis-aligned, diagonal, negative and
   coincident points, negative fractional sample positions. Gating follows the contract
   exactly:
   - a difference fails the run unless the **old** computation had a NaN among its inputs or
     intermediates (the harness tracks that per check), or it is the B10 check with a `+0`
     meeting a `-0` on the same axis;
   - infinities gate like any other value;
   - a NaN that only the new expression produces always fails.
   Exempted cases are counted and printed per check, so the accepted contract is shown, not
   hidden, split into "payload only" (both sides hold a NaN in the same place, only its bits
   differ) and "value-changing". Measured in Phase 2: value-changing only in B10 and B12;
   payload-only also in A13, B3, B5, B6, B8 and B11, because which NaN payload survives an
   addition or multiplication depends on the operand order the compiler happens to emit.
3. **Permanent tests.** Each new method gets its own file with exact assertions (not
   tolerances). Each affected public API gets its mirrored tests extended **before** the
   production code changes (Phase 1), asserting exact equality against the scalar formula
   written out in the test, so the old arithmetic becomes the oracle for the new. Float
   vectors are compared by the bit patterns of their components, because plain equality
   treats `+0` and `-0` as the same value.
4. **Existing guards.** `test/integration/testdata/generatorOutputHashes.json` (`rmg` and
   `model` hashes), the PNG pixel tests, the GUI goldens. No `-update` flag of any kind is
   used and `common_generator.GeneratorOutputVersion` is not touched. The GUI comparer
   tolerates a per-channel drift of 64, so the goldens are a smoke test here, not the proof:
   everything the GUI draws comes from layouts and geometry that leg 1 compares bit for bit.

## Benchmark procedure

Rewritten after Phase 1, when identical binaries were measured against each other and the
first procedure (fixed iteration counts, a 2% band) reported up to eleven false regressions.

- Benchmarks: `BenchmarkTemplateGenerator_Generate`,
  `BenchmarkPreviewLayoutService_BuildPreviewLayout`,
  `BenchmarkPreviewGeneratorService_CreatePreviewImage` (with the new zone cases),
  `BenchmarkZoneEditorDialog_IdleFrame`, `BenchmarkEditorWindow_TabCycling`, plus the scratch
  package `.agent/memories/batch-p/bench` (`BenchmarkScatterLayout_Fixed`,
  `BenchmarkDelaunay_Fixed`: seeded positions, the sizes of the `Random*` layout cases). The
  `Random*` cases generate a fresh random template per run, so neither their time nor their
  allocations are comparable between binaries: they are informational and the scratch cases
  gate in their place.
- Binaries are compiled once per state into scratch, from `test/performance`:
  `go test -c -o <scratch>\bench-<state>.exe .`,
  `go test -c '-tags=integration_test,gui' -o <scratch>\bench-<state>-gui.exe .`, and from the
  repository root `go test -c -o <scratch>\bench-<state>-scratch.exe ./.agent/memories/batch-p/bench`.
  The baseline set is `bench-before*.exe`.
- One round: `& .agent\memories\batch-p\run-bench2.ps1 -State <state> -Round <name>
  [-Only 'raster,scatter'] [-OutState <alias>]`. It runs every benchmark with
  `-test.run=^$ -test.bench=^<Name>$ -test.benchtime=300ms -test.count=4 -test.benchmem`, the
  process pinned to the six performance cores (affinity `0xFFF`), and writes
  `bench-out\<state>-<round>.txt`.
- Rounds alternate: before r1, after r1, before r2, after r2, and so on, four rounds each.
- Compare: `node .agent\memories\batch-p\compare-bench3.js .agent\memories\batch-p\bench-out
  <before> <after>`. Per sub-benchmark and round it takes the fastest sample and the ratio
  after/before.

**What the gate can and cannot see on this machine.** Measured with the baseline binary
against itself (four pinned, interleaved rounds, kept in `bench-out\calib-pinned`):

| Quantity | Run-to-run behaviour of identical binaries | Gate |
| --- | --- | --- |
| allocs/op | identical, except `TabCycling` (4302 to 4377) and a rare +1 on raster cases | hard: the smallest after value may not exceed the largest before value |
| B/op | identical within a few bytes | hard: reported, any rise explained or removed |
| ns/op, raster / scatter / idle frame | per-round ratio mostly within 4%, single outliers to 30% | a median ratio above 1.05 that holds in at least three of four rounds |
| ns/op, layout | within about 8% | median ratio above 1.10, three of four rounds |
| ns/op, generation and Delaunay | 10 to 20% between rounds, even best of 75 samples | median ratio above 1.20, three of four rounds; otherwise informational |

A timing failure is repeated once with four more rounds before anything is reverted. Because
timing cannot resolve a few percent here, the hot paths get a machine-independent check as
well: for `drawAsset`, `calculateBilinearInterpolation`, `drawLine`, `drawDashedLine`,
`fitToCanvas` and `nudgeZonesOffEdge` the instruction count of the compiled function
(`go tool objdump -s <function> <binary>`) is compared between the before and after
binaries, together with the inlining and escape diagnostics. The owner is told about this
resolution limit in the final report.
## Coverage rule

The floor is 6312 / 8628 and is compared as an exact fraction. This batch replaces several
statements with one, which shrinks both numbers. Rules:

- The uncovered statement count must not rise.
- The fraction must not fall. If it falls only because covered statements were removed, add
  tests for reachable uncovered branches in the touched files (AGENTS.md §2.3 asks for that
  anyway) until it is back at or above the baseline fraction. Unreachable branches go to
  [test_observations.md](../backlog/test_observations.md). The floor is never lowered here; if
  it truly cannot be held, stop and ask the owner.
- Every statement added or changed in this batch is covered, GUI files excepted (integration
  suite).

## Phase 0: Baseline (no Go edit)

Status: Complete

- [x] Confirm `git status --short --untracked-files=all` shows only this plan and the owner's
      own staged change (on 2026-12-22: a one-word comment fix in
      `zoneEditorGeometryService.go`, staged by the owner; leave it staged and untouched, and
      apply A13 to the working copy on top of it). Record branch and HEAD here.
- [x] Write a content-hash manifest:
      `go run ./.agent/memories/tools/manifest write .agent/memories/batch-p/manifest-0.tsv`.
- [x] Run the full gate: `& .agent\memories\tools\gate.ps1 -OutDir .agent\memories\batch-p\gate-0`.
      Keep `packages.txt` as the comparable package list.
- [x] Record `go version` and `go env GOAMD64 GOARCH` (expected `v1`, `amd64`).

### Verification Plan

- Every gate step prints `exit=0 failures=0`; `failure files: 0`; `gofmt listed: 0`;
  `staged: []`; the lint log ends with `0 issues.` **and** the step exit code is 0.
- Coverage equals 6312 / 8628. A different denominator with no code change means a toolchain
  change: stop and report before continuing.

### Phase Summary

Done 2026-12-22 on `AD/vector_arithmetics` at `2f10f647`, Go 1.27.5 windows/amd64, `GOAMD64=v1`.
Working tree: this plan (untracked) and the owner's staged one-word comment fix in
`zoneEditorGeometryService.go`; nothing else. Gate (`.agent/memories/batch-p/gate-0`): every step
exit 0 with 0 failures, no `.failure` file, lint 0 issues, `wire diff` clean, `gofmt` lists
nothing, both `go mod tidy -diff` clean. Coverage **6312 / 8628 (73.1572%), 72 packages**, 2316
uncovered, equal to the handoff floor. Manifest: `manifest-0.tsv`, 2445 entries.

## Phase 1: Safety net on the untouched code (test files and scratch only)

Status: Complete

No production file changes in this phase. Everything written here must pass against the
current implementation.

- [x] Add zone cases to `BenchmarkPreviewGeneratorService_CreatePreviewImage` in
      [preview_raster_test.go](../../test/performance/preview_raster_test.go): interior zones
      with fractional centres (fitter stays the identity), zones near the border (fitter
      active), a zone radius that gives a scale other than 1, player and neutral zones mixed,
      and arena connections (marker stamps). The `Positions` map stays non-empty, otherwise
      `CreatePreviewImage` returns before drawing. Update the comment that says the layout
      holds no zones. Existing cases keep their names and inputs.
- [x] Extend the mirrored tests of the affected public APIs with exact assertions against the
      scalar formula, adding only what is missing (axis, diagonal, negative, degenerate):
  - `test/unit/internal/helpers/math/calculatePointTowards_test.go` (A1);
  - `.../geometry_helpers/delaunayTriangulation/createDelaunayTriangulation_test.go` (A8,
    A9b: both winding orders, collinear points, a duplicate point);
  - `.../geometry_helpers/positionBounds/getPositionBounds_test.go` (B9: negative
    coordinates, a single point);
  - `.../preview_service/previewLayoutService/buildPreviewLayout_test.go` (A4, A9a, A12, B1,
    B6, B7, B10: ring, ring with hub, multi-hub, balanced rings, fixed, scatter with a zone
    on a connection line, one zone, all zones on one axis);
  - `.../preview_service/previewGeneratorService/createPreviewImage_test.go` (A3, A6, B12,
    B13: dashed connector, active fitter with zones, identity fitter);
  - `.../asset_provider/assetProvider/` (A11, A15: a fractional centre; a centre left of the
    canvas for clipping; a non-unit scale; and centre `48.25` at scale 1, where the leftmost
    destination pixel samples the asset at `-0.25` and truncation toward zero matters);
  - `.../connection_editor/zoneEditorGeometryService/buildGeometry_test.go` (A13: `MidPoint`
    of a straight and a bulged edge);
  - `.../connection_editor/zoneEditorService/findOpenPosition_test.go` (A14: the chosen grid
    point for an empty and a crowded list);
  - `.../topology/squareTopology/createTopologyVariant_test.go` (A5),
    `.../geometricTopology/createTopologyVariant_test.go` (B3, B4: petal rim and tip
    positions), `.../geometricHubTopology/createTopologyVariant_test.go` (B5, B14: interior
    polygons of two, three and five vertices; for three to five players the final stable and
    corner coordinates against the complete scalar projection written out in the test, since
    the radii themselves are private and recovering them from positions would add rounding),
    `.../position_layout/positionLayoutService/createPositionsFromPlans_test.go` (B8: exact
    positions per tier; the clamp itself is tested on `Vec2.Clamp`),
    `.../tournament_variant/balancedClusterService/createClusterVariant_test.go` (A10, B2:
    both player indexes, a one-zone cluster for the span floor).
  Existing regression assertions stay as they are.
- [x] GUI sites (A2, A7, B11): check `test/integration/gui/zoneEditorPointer_integration_test.go`
      and `zoneEditorCanvasMapping_integration_test.go`. Dead zone, drag and placement are
      covered; add one drag and one add-zone case that land outside the 0.04 to 0.96 band, as
      data assertions on the stored position (no new snapshot). They follow the file's own
      convention: serial, no `t.Parallel()` (the tests need the GPU window to themselves), and
      `openZoneEditor(t, geometricHubLayout, false)`.
- [x] Write the snapshot program and capture
      `.agent/memories/batch-p/snapshot-0.txt`; run it twice and confirm the two captures are
      identical (it must be deterministic before it can prove anything).
- [x] Write the scratch scatter benchmark (`.agent/memories/batch-p/bench/`), fixed inputs.
- [x] Build the baseline binaries (`bench-before.exe`, `bench-before-gui.exe`, and the scratch
      one) and run two baseline rounds of every benchmark to get the noise bands.
- [x] Unit test style: `t.Parallel()`, Arrange / Act / Assert, one assertion per test,
      `Test{Scenario}_{ExpectedBehavior}`, testify only, private helpers below the tests.
      `gofmt -l` on new and edited test files, fix exactly what it lists.

### Verification Plan

- `git status --short` lists no file under `internal/` or `app/`.
- `go test ./test/unit/... -count=1`, `go test '-tags=integration_test' ./test/integration/...
  -count=1` and `go test '-tags=integration_test,gui' ./test/integration/gui/... -count=1`
  exit 0; no `.failure` file.
- `go vet ./test/performance/...` exits 0 and `go test '-bench=CreatePreviewImage'
  '-run=^$' -benchtime=1x ./test/performance/...` runs the new cases.
- `go run ./cmd/testlayoutcheck .` passes; lint reports 0 issues with exit code 0.
- Phase Summary records: the noise band and the baseline median ns/op, B/op and allocs/op of
  every sub-benchmark.

### Phase Summary

Done 2026-12-22. No file under `internal/` or `app/` changed in this phase.

- **Benchmark cases** added to `preview_raster_test.go`: `ArenaRoaded_32`, `ZonesInterior_24`,
  `ZonesFitted_24`, `ZonesFittedShrunk_24`, `ZonesFittedEnlarged_24`,
  `ZonesFittedDirectRoaded_24_32` (helper `newRasterZones`). Existing cases keep their names
  and inputs.
- **Test helpers** (new): `test/test_helpers/positionBits.go` (`PositionBits`,
  `PositionBitsByName`, `PositionFingerprint`) and `generatorPositions.go`
  (`GeneratorPositions`). Exact comparisons go through bit patterns.
- **Unit tests extended, all passing on the untouched code:** `calculatePointTowards_test.go`
  (+2, scalar oracle), `getPositionBounds_test.go` (+2), `createDelaunayTriangulation_test.go`
  (+1, recorded edges), `findOpenPosition_test.go` (+3, exact grid points),
  `buildGeometry_test.go` (+1, label blend), `buildPreviewLayout_test.go` (+8: ring, ring with
  hub and multi-hub against the scalar polar formula; balanced rings, scatter with a zone on a
  line, scatter chain radius, fixed, fixed one-row as recorded fingerprints),
  `createPreviewImage_test.go` (+1 recorded canvas, the near-border fixture),
  `drawPlayerZone_test.go` (+4 recorded canvases, one of them the `-0.25` sample),
  `drawBackground_test.go` (+1), `createPositionsFromPlans_test.go` (+1, scalar oracle),
  `createClusterVariant_test.go` (+4: two fingerprints, lone spawn zone, connection order),
  `squareTopology` (+1, nearest spoke oracle), `geometricTopology` (+1 fingerprint),
  `geometricHubTopology` (+5 fingerprints, two to six players with interiors).
  Where a formula can be written out it is the oracle; where the math is too long (ring
  fitting, relaxation, hexagon geometry) a recorded fingerprint pins every coordinate bit,
  following the recorded canvas hashes the suite already used.
- **GUI integration:** two serial data-assertion cases in
  `zoneEditorPointer_integration_test.go` (drag into the top-left corner stores `0.04`, a zone
  placed in the bottom-right corner stores `0.96`).
- **Snapshot** (`.agent/memories/batch-p/snapshot`, binary `snapshot.exe`): `snapshot-0.txt`,
  189,717 lines (774 generated templates, 2,751 layouts, 773 editor geometries, 46 canvases,
  241 helper results), byte-identical over 13 runs.
  SHA-256 `8657123C735EEAAFE0484027E2EFB294F23230431F6049C40636C50403665A26`.
- **Found, not part of this batch (record for the owner):** Fractal with 8 players and 1
  neutral zone is not reproducible. Its components are bridged through a distance tie and the
  chosen pair changes between runs (`Bridge-B-C` in one run, `Bridge-G-H` in another). The
  snapshot keeps only the positions of that case. The generator hash guard does not see it
  because it pins 4 players and 6 neutrals.
- **Benchmarks:** baseline binaries `bench-before.exe`, `bench-before-gui.exe`,
  `bench-before-scratch.exe`. The first procedure proved unusable on this machine and was
  replaced (see **Benchmark procedure**, which holds the measured noise).
- **Gate after the phase** (`gate-1`, before the line-length fix): every suite exit 0, no
  `.failure` file, layout check passed, coverage 6313 / 8628. Lint reported six `golines`
  findings on the new recorded-hash lines; they were wrapped by hand in the house shape and
  lint is at 0 issues, exit 0.

## Phase 2: Vec2 methods, their tests, the harness

Status: Complete

- [x] Add `Angle`, `Vec2FromPolar`, `Min`, `Max`, `Clamp`, `ChebyshevLength` to
      [vec2.go](../../internal/helpers/data/vec2.go) exactly as specified.
- [x] One test file per method under `test/unit/internal/helpers/data/vec2/`:
      `angle_test.go`, `vec2FromPolar_test.go`, `min_test.go`, `max_test.go`, `clamp_test.go`,
      `chebyshevLength_test.go`, plus `distance_test.go` and `rotateClockwise_test.go` for the
      two existing methods that have none. Cases: axis-aligned, diagonal, negative, zero
      vector, an integer vector for each generic method, and the edge that matters (all four
      quadrants and a negative-zero component for `Angle`; zero radius and a quarter turn for
      `Vec2FromPolar`; equal and mixed-order components for `Min`/`Max`; below, inside, above
      and exactly on the bounds for `Clamp`; a negative dominant component for
      `ChebyshevLength`). Float results are compared exactly and by bit pattern, so a
            signed zero cannot hide: single floats through `math.Float64bits` against the
            standard-library expression, float vectors as the pair of their component bit patterns
            (this matters for `Min`, `Max`, `RotateClockwise` and a zero-radius polar point).
            Integer vectors use plain `assert.Equal`.
- [x] Write the differential harness and run it: `go run ./.agent/memories/batch-p/diff`.
      Save the output as `.agent/memories/batch-p/diff-output.txt`.
- [x] Any check that differs outside the contract moves to **Exclusions** with the input that
      broke it, and its replacement is dropped from the later phases.

### Verification Plan

- `go build ./...` exits 0; `go test ./test/unit/internal/helpers/data/... -count=1` exits 0.
- The harness exits 0 with one `OK` line per expression (32, covering 39 sites). Its
  value-changing NaN exemptions appear only on B10 and B12; exemptions elsewhere are
  NaN-in, NaN-out with different payload bits.
- The snapshot is unchanged (`snapshot-2.txt` identical to `snapshot-0.txt`).
- `go run ./cmd/testlayoutcheck .` passes; lint on the two touched folders reports 0 issues.

### Phase Summary

Done 2026-12-22.

- `vec2.go` gained `Vec2FromPolar`, `Min`, `Max`, `Clamp`, `ChebyshevLength`, `Angle`, with
  the bodies fixed in **New API**.
- Eight new test files under `test/unit/internal/helpers/data/vec2/` (six for the new
  methods, `distance_test.go` and `rotateClockwise_test.go` for the two existing methods that
  had none). All float results are compared by bit pattern.
- Harness (`.agent/memories/batch-p/diff`, output in `diff-output.txt`): 32 expressions
  covering 39 sites, between 1.0 and 4.0 million inputs each, **0 mismatches**. NaN inputs
  change a value only in B10 (733,089 cases) and B12 (55 cases), exactly the two cases the
  owner accepted; in A13, B3, B5, B6, B8 and B11 they only change the payload bits of a NaN
  that both sides return. B10 signed-zero exemptions: 2,095.
- Snapshot unchanged (`snapshot-2.txt` identical to `snapshot-0.txt`).
- No row was dropped: every replacement goes ahead.

## Phase 3: Replacements with existing methods

Status: Complete

One file at a time, through the edit tools, only rows that passed Phase 2.

- [x] A1 `CalculatePointTowards`.
- [x] A2 `zoneDragLeftDeadZone`, A7 `ensureManualPositions`.
- [x] A3 `drawDashedLine`.
- [x] A4 `nudgeZonesOffEdge`, A9a `fitToCanvas`.
- [x] A5 `nearestIndexInRange`.
- [x] A6 `newAssetFitter` closure.
- [x] A8 and A9b in `delaunayTriangulation.go`.
- [x] A10 `createPositions` (uses `Max` from Phase 2).
- [x] A13 `buildEdges`.
- [x] A14 `FindOpenPosition` and A15 `DrawBackground`.
- [x] Per file: remove imports that became unused, run `golangci-lint fmt --diff <file>` and
      keep the house wrapping.

### Verification Plan

- `go build ./...` and `go vet ./...` exit 0.
- `go test ./test/unit/... -count=1` exits 0 (the Phase 1 tests are the regression net).
- `go test '-tags=integration_test' ./test/integration/... -count=1` exits 0 and
  `git status --short` shows `generatorOutputHashes.json` unmodified.
- `go test '-tags=integration_test,gui' ./test/integration/gui/... -count=1` exits 0; no
  `.failure` file under `test/`.
- The snapshot is unchanged (`snapshot-3.txt` identical to `snapshot-0.txt`).

### Phase Summary

Done 2026-12-22. Rows A1 to A10 and A13 to A15 applied, one file at a time. `math` imports
that became unused were removed (`zoneEditorInteractionState.go`). In A6 the centre point was
first built inside the closure; Phase 4 hoisted it (see there).

Verification: `go build`, `go vet` exit 0; unit, integration and GUI suites exit 0 with no
`.failure` file; no fixture, golden or hash file modified; `snapshot-3.txt` identical to
`snapshot-0.txt`.

During this phase the owner committed his staged comment fix as `6cc3352c` ("fixing my own
comment"); HEAD moved from `2f10f647`, the code the baseline binaries were built from is the
same.

## Phase 4: Call sites of the new methods

Status: Complete

- [x] B1 `positionAngle`, B2 `sortTiersByAngle`.
- [x] B3 `circlePoint`, B4 `buildPetal` (delete the closure), B5 `computeInteriorPositions`,
      B14 `newHexagonCapGeometry`.
- [x] A12 `canvasMetrics.center` together with B6 `layoutRingOrHub` / `layoutMultiHub` and
      B7 `placeRings`, and the remaining `center()` callers in `layoutGeometry.go`.
- [x] B8 `CreatePositionsFromPlans`.
- [x] B9 `GetPositionBounds`, B10 `getMinMaxPositions`.
- [x] B11 `moveDraggedZone`, `addZoneAt`.
- [x] B12 `newAssetFitter`, B13 `drawLine`.
- [x] Same import and formatting care as Phase 3.
- [x] Inlining diagnostics (recorded, not a gate): `go build '-gcflags=-m'` on the touched
      packages, note which `data.Vec2` calls were inlined at the per-edge and per-segment
      sites (`drawLine`, `drawDashedLine`, `fitToCanvas`, `nudgeZonesOffEdge`) and that
      nothing new escapes to the heap there.

### Verification Plan

- The same five checks as Phase 3 (`snapshot-4.txt` identical to `snapshot-0.txt`).
- `go run ./cmd/testlayoutcheck .` passes.
- Build `bench-mid.exe` and run the layout, generation and raster benchmarks against the
  baseline binaries per **Benchmark procedure**; all pass.

### Phase Summary

Done 2026-12-22. Rows B1 to B14 and A12 applied. `canvasMetrics` now holds `center`; the
`center()` method and the `cx` / `cy` fields are gone. In `newAssetFitter` one `centerPoint`
serves the loop (B12) and the returned closure (A6), so the closure captures 16 more bytes:
B/op of the fitted raster cases rises by exactly 16 bytes on about 13.4 MB, allocations
unchanged. Import fallout fixed in `assetFitter.go`, `zoneEditorDialog.go` (`math` removed) and
`geoHubGeometry.go` (`data` added).

Verification:

- Gate `gate-4`: build, vet, every suite exit 0, no `.failure` file, layout check passed,
  `wire diff` clean, `gofmt` empty. Lint first reported two `godoclint` findings and one
  `golines` finding on Phase 2 files (never linted until now); fixed, lint 0 issues, exit 0.
- Coverage **6309 / 8619 (73.1987%)** against the floor 6312 / 8628 (73.1572%): nine
  statements fewer in total, uncovered 2310 against 2316.
- `snapshot-4.txt` identical to `snapshot-0.txt`.
- Inlining (`inline-phase4.txt`): every `Vec2` method used in `preview_service`,
  `geometry_helpers`, `asset_provider` and `helpers` is inlined at its call sites, the new
  `Angle`, `Min`, `Max`, `Clamp`, `ChebyshevLength` included; no new heap escape. Only
  `Vec2FromPolar` stays a call (26 instructions).
- Instruction counts, before against after (`go tool objdump`): `drawLine` 189 / 189,
  `drawDashedLine` 147 / 147, `nudgeZonesOffEdge` 221 / 221, `drawAsset` 217 / 217,
  `calculateBilinearInterpolation` 173 / 173, `fitToCanvas` 206 / 214 (the bounds loop is
  inlined into it), `inCircumscribedCircle` 57 / 60, `CalculatePointTowards` 59 / 61,
  `DrawBackground` 134 / 142 (outside the pixel loop), `placeRings` 278 / 268,
  `layoutMultiHub` 398 / 386, `circlePoint` 29 / 18.
- Benchmarks, `bench-before*` against `bench-mid*`: allocs/op identical on every case
  (`TabCycling` inside its own spread). Timing: the machine was noisier than during
  calibration (per-round ratios between 0.5 and 1.8 for one and the same case). The first
  four rounds flagged four cases, a repeat of four more rounds flagged nine different ones and
  cleared the first four, and all eight rounds together are within the gate: median ratio per
  family 1.013 (raster, 18 cases), 0.996 (scatter, 12), 0.990 (idle frame, 4). Files:
  `bench-compare-mid.txt`, `bench-compare-mid-repeat.txt`, `bench-compare-mid-combined.txt`.
  No consistent slowdown, but the timing gate cannot resolve less than several percent here.

## Phase 5: Per-pixel asset sampling (A11), conditional

Status: Complete

- [x] Apply sub-sites a to e of A11 in `assetProvider.go`.
- [x] Build `bench-a11.exe`; run the raster benchmark (zone cases included) on `bench-mid.exe`
      and `bench-a11.exe` per **Benchmark procedure**.
- [x] Decision: keep A11 when it passes. Otherwise restore the sub-sites that run per pixel
      (b to e) with the edit tools and measure again with only sub-site a, which runs once per
      asset. If that fails too, restore a as well. A15 is a separate row in the same file and
      stays. Whatever is restored is recorded under **Exclusions** with both figures; the
      tests stay.

### Verification Plan

- `go test ./test/unit/internal/services/asset_provider/...
  ./test/unit/internal/services/preview_service/... -count=1` exits 0.
- The snapshot is unchanged (`snapshot-5.txt` identical to `snapshot-0.txt`), canvases
  included.
- The benchmark figures and the decision are written in the Phase Summary.

### Phase Summary

Done 2026-12-22. **A11 is kept, all five sub-sites.**

- Unit tests of `asset_provider` and `preview_service` pass unchanged, the recorded canvases
  included (fractional centre, clipping at the left edge, enlarged sprite, the `-0.25`
  sample). `snapshot-5.txt` is identical to `snapshot-0.txt` (46 canvases among it).
- Instruction counts, Phase 4 state against A11: `drawAsset` 217 / 224,
  `calculateBilinearInterpolation` 173 / 177.
- Raster benchmark, `bench-mid.exe` against `bench-a11.exe`, six interleaved rounds on a quiet
  machine (`bench-compare-a11.txt`): median ratio between 0.978 and 1.005 on all 18 cases
  (zone cases 0.978 to 1.000), allocs/op and B/op identical. Inside the gate.
- Gate `gate-5` on the complete change: every step exit 0, lint 0 issues, coverage
  6309 / 8619, no `.failure` file, nothing staged.
- Manifest against `manifest-0.tsv`: 10 files added, 42 changed, none removed. The changed set
  is this plan's files plus `.vscode/settings.json`, which the owner changed and committed
  himself as `c80b254d` ("added dictionary word"). Nothing under `data/`, `internal/entities/`,
  `internal/registry/`, no Wire file, no golden, no hash fixture.

## Phase 6: Final gate, review, documents

Status: Complete

- [x] Full gate: `& .agent\memories\tools\gate.ps1 -OutDir .agent\memories\batch-p\gate-final
      -PackageList .agent\memories\batch-p\gate-0\packages.txt`.
- [x] Apply the **Coverage rule**.
- [x] Final benchmarks: build `bench-after.exe` and `bench-after-gui.exe`, run all benchmarks
      against the baseline binaries per **Benchmark procedure**.
- [x] Re-run the harness and the snapshot.
- [x] Manifest: `manifest write` again and `manifest compare` against `manifest-0.tsv`; the
      changed set must be exactly the files this plan names. Nothing under `data/`,
      `internal/entities/`, `internal/registry/`, `internal/composition/wire_gen.go` and no
      golden or hash fixture changed.
- [x] Independent implementation review on `gpt-6.3-astra`, given the diff against HEAD, the
      list of new files, this plan, the harness output and the snapshot comparison. Fix what
      it finds; record what was declined and why.
- [x] **After any review fix: repeat the gate, the harness, the snapshot, the affected
      benchmarks and the manifest.** The figures reported to the owner are from that last run.
- [x] Documents:
      [review](../backlog/review-gpt-6-astra-09-07.md) (§4.1 with what was done, the contract
      and the exclusions; the Batch P row of §9; the progress paragraph),
      [owner_findings.md](../backlog/owner_findings.md) (remove the Vec2 entry once the review
      marks it fixed),
      [test_observations.md](../backlog/test_observations.md) (GUI sites covered only by the
      integration suite, if not already listed), the `.agent/memories` notes that changed
      (coverage floor, settled decisions for Batch P, the fused multiply-add and NaN facts),
      [session-carry-forward.md](../session-carry-forward.md) rewritten for the next session.
- [x] The handoff and the final message both carry the reminder about the owner's
      `zoneEditorGeometryService.go` follow-up.
- [x] Fill in **Final Recap** and **Deployment Plan**.

### Verification Plan

- Gate output as in Phase 0, plus `wire diff` silent with exit 0.
- `git --no-pager diff --cached --stat` prints nothing.
- Every link in the edited documents resolves to an existing file.

### Phase Summary

Done 2026-12-22.

- **Implementation review** (`gpt-6.3-astra`), round one: REJECT with eight findings, none in
  production code. One blocker: the balanced-cluster connection test could not fail whatever
  the angles were. Seven gaps in the tests: the scatter fingerprint did not reach the
  `RotateClockwise` branch, the `-0.25` sample fell on transparent texels, no exact assertion
  on `ensureManualPositions`, no five-vertex hub polygon and no scalar projection of the
  stables and corners, `Angle` without fixed quadrant cases, no straight-edge label test. One
  note on a negative-zero canvas side (already limited in the contract).
- **Fixes, tests only:** a two-ring cluster fixture, a zone exactly on the only connection
  line, a background canvas that starts left of the origin, two more serial GUI assertions
  (other zones keep position / side, every zone owns its pointer), five-interior hub
  fingerprints plus a scalar restatement of the hexagon-cap construction for three to five
  players, four fixed quadrant cases, the straight-edge label. Each of the new tests was
  shown to fail under a temporary mutation of the line it guards.
- **Old code as the reference:** HEAD was exported with `git archive` into
  `.agent/memories/batch-p/old-tree` and the current test tree laid over it. On the old
  production code the whole unit suite passes (196 packages; only tests with unfilled
  placeholders failed, and their values were then recorded from that run), and the new GUI
  cases pass there too. On the new code: 200 packages pass.
- **Snapshot, extended** (exact-on-line fixtures, backgrounds on offset canvases): old tree
  against working tree byte-identical, 189,817 lines
  (SHA-256 `5BCE78814B666CCE19DA6F70BF98B3467FD943AE2E3D924E253CF15427586031`).
- Round two: APPROVE WITH CHANGES (two comments that claimed too much, a nil pointer that
  could count as distinct); applied.
- **Final gate** (`gate-final`, after the last edit): build, vet, unit, untagged, integration,
  GUI: exit 0, no `.failure` file; layout check passed; lint 0 issues, exit 0; `wire diff`
  clean; `gofmt` empty; both `go mod tidy -diff` clean; nothing staged.
  Coverage **6309 / 8619 (73.1987%)**, uncovered 2310 (baseline 6312 / 8628, 73.1572%, 2316).
- **Harness** re-run: 32 expressions, 39 sites, 0 failed.
- **Final benchmarks**, `bench-before*` against `bench-after*` (`bench-compare-final.txt`,
  `bench-compare-final-8rounds.txt`): allocs/op identical on every case. Four rounds flagged
  `PortalRoadless_32` (median 1.050) and the 860 ns case `Zones2_Seed3` (1.061); four more
  rounds for raster and scatter put all cases inside the gate: median ratio 1.003 over the 18
  raster cases (0.981 to 1.052), 0.999 over the 12 scatter cases. Generation, layout, idle
  frame and tab cycling inside their bands.
- **Manifest** against `manifest-0.tsv`: 10 added, 42 changed, 0 removed, all named by this
  plan except `.vscode/settings.json` (the owner's own commit `c80b254d`).
- **Documents:** review §4.1 marked fixed with a self-contained resolution, §9 row and the
  progress paragraph; the Vec2 entry removed from `owner_findings.md`; memory notes updated
  (coverage figures, benchmark method, the old-tree technique, Batch P decisions);
  `session-carry-forward.md` rewritten. `test_observations.md` needed no change (the zone
  editor dialog files are already listed as integration-suite territory).

## Final Recap

Batch P delivers review §4.1 (owner request O20). `data.Vec2` gained six operations
(`Angle`, `Vec2FromPolar`, `Min`, `Max`, `Clamp`, `ChebyshevLength`) and 39 handwritten
calculations in 22 production files now use vector operations. Nothing was dropped and
nothing outside the site table was touched.

The owner's bar was bit-identical results. It holds for every input that produces no NaN, on
the shipped amd64 targets, and is proven three ways: the unit suite (with about fifty new
exact tests) passes on an export of the old production code and on the new code; a
189,817-line snapshot of public output (layouts, generated positions, editor geometry, canvas
hashes) is byte-identical between the two; an old-against-new harness found no difference in
32 expressions over 1 to 4 million inputs each. No generator hash, golden or PNG expectation
moved; `GeneratorOutputVersion` is unchanged.

Performance: allocations identical everywhere; 16 B/op more on fitted previews (closure
capture); hot loops compile to the same or nearly the same size; timing shows no consistent
change but cannot resolve a few percent on this machine.

Decisions the owner made: NaN and signed-zero cases accepted; no tolerance (so `elenInv`
stays); zone cases committed to the raster benchmark; random layout benchmark cases
informational; A14, A15 and B14 included.

Open after this batch: the owner's separate rework of `zoneEditorGeometryService.go` on the
same branch; the non-reproducible Fractal case (8 players, 1 neutral).

## Deployment Plan

Nothing is staged or committed by the assistant. For the owner:

1. Review the working tree on `AD/vector_arithmetics` (HEAD `c80b254d`): 22 production files,
   18 changed test files, eight new test files and two new test helpers, and the documents
   under `.agent`.
2. Optional checks: `go build ./...`, `go test ./test/unit/... -count=1`,
   `go test '-tags=integration_test' ./test/integration/... -count=1`,
   `go test '-tags=integration_test,gui' ./test/integration/gui/... -count=1`,
   `golangci-lint run ./...`, `go run ./cmd/testlayoutcheck .`.
3. Stage, commit and push; open the pull request. CI compares coverage as a percentage:
   73.20% against 73.16% on `master`.
4. No generator version bump, no hash re-record, no golden update, no Wire regeneration.
5. After the commit, the scratch under `.agent/memories/batch-p/` (about 462 MB with the old
   tree and the benchmark binaries) and this plan can be deleted.
