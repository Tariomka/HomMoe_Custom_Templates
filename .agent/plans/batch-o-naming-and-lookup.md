# Batch O: focused naming and lookup (review §2.8, §2.10)

Two separate behaviour-preserving changes. Rename `internal/services/zones` to
`internal/services/zone_services` and its nested `zone_interfaces` to `zone_service_interfaces`
(§2.8, O16). Replace the private `neutralRowsForQuality` with a public `GeneratorConfig` method
(§2.10, O19). A third phase adds the seven dedicated test files the two touched structs lack.

Branch `AD/service_renaming_work`, base owner HEAD `c4f41cda` (`d188aa9`, PR #57, plus one
docs-only owner commit touching three `.agent` documents).
Review items: [§2.8, §2.10 and §9's O row](../backlog/review-gpt-6-astra-09-07.md).

## For Future Agents
As work proceeds: mark checkboxes `- [x]` as items complete; when a phase is done,
set its status to `Complete` and write its **Phase Summary** (what was done, key
decisions, anything needed to continue with zero context); run the phase's
**Verification Plan** and record the result before moving on. When all phases are
done, fill in **Final Recap** and **Deployment Plan**.

Read [AGENTS.md](../../AGENTS.md) and [the handoff](../session-carry-forward.md) first.
Batches A–N are closed; never revisit them. Raw artifacts (escape-analysis output, benchmark
output, coverage profiles, the file list, the rename program) go to gitignored
`.agent/memories/batch-o/` (the owner's `air` watcher can wipe `tmp/`). The owner reviews
**once, at the end** (O14): run every phase in order, keep each phase green, and do not stop
for commits between phases. Never stage, commit, stash or switch branches. Files are moved in
the working tree only (never `git mv`, it stages).

Scoping is finished and the owner confirmed the read-back (2026-12-21). Do not re-ask the
decisions below. **No Go edit before the owner approves this plan.**

## Owner decisions (2026-12-21)

| ID | Decision |
| --- | --- |
| O1 | The interface package is **nested**: `internal/services/zone_services/zone_service_interfaces` (the review's target and AGENTS.md §4.2.2), not the sibling the O16 note literally names. |
| O2 | `zones/utils` keeps the package name `utils`; only its import path changes. |
| O3 | Import style: the redundant `zone_services` alias is **dropped** in the 23 files that have it, and the 35 bare `zones.` users switch to `zone_services.`. |
| O4 | Mechanism: a **throwaway Go AST program** under `.agent/memories/batch-o/rename/`, run over an explicit file list. It rewrites import paths, package clauses and package qualifiers only. It is never shipped. |
| O5 | Moves are plain filesystem moves; Git shows delete plus add until the owner stages. |
| O6 | Documents to update: AGENTS.md §4.2.2 example 2, the README tree line and dependency diagram, `test_observations.md`, the delivered O16 **and O19** entries of `owner_findings.md` (removed), and the review file (§2.8 and §2.10 marked fixed with progress notes, row O). |
| O7 | The linter auto-fix (`golangci-lint run ./... --fix`) may run after the rename for `gci` / `golines` fallout. Its result is diffed against the file list. |
| O8 | Method: `func (this *GeneratorConfig) GetNeutralMandatoryContent(quality neutral_zone.Quality) []template_model.MandatoryContentItem`, **pointer receiver** like its twelve siblings. |
| O9 | The driver's private `getNeutralContentRows` ([stateZoneContent.go](../../app/gui/drivers/stateZoneContent.go)) is **not touched**. |
| O10 | **All seven** missing dedicated test files are added in this batch, in their **own Phase 3**, so Phase 1 stays naming-only. |
| O11 | Allocation evidence: escape-analysis diff of `providers` and `config` **and** `BenchmarkTemplateGenerator_Generate` with `-benchmem`, before and after. |
| O12 | Baseline: the `d188aa9` measurement is reused (HEAD differs by three `.agent` documents). Phase 0 only re-confirms build and unit tests on HEAD. |
| O13 | Plan and implementation reviews run on **GPT-6.3 Astra**. |
| O14 | One plan, all phases end to end, one owner review and commit at the end. Rename first, lookup second. |

Accepted assumptions (stated in the read-back; the owner raised no objection):

- No exported symbol, file name or behaviour changes in Phase 1. Test package names follow the
  file folder (`zoneFactory_test`, and so on), so they stay.
- `wire_gen.go` is never edited by hand or by the program; `wire gen` rewrites it.
- The new method's doc comment carries the read-only borrowed-slice contract.
- Both provider callers keep their inputs (`zone.Quality`, `this.tierService.ResolveQuality(zone)`)
  and their `cloneContentItems` wrap.
- Phase 3 changes no production code.
- Lint stays at 0. Native Linux, Steam Deck and the race detector are unavailable. No in-game
  result is claimed.

Added while planning and **decided by the owner with the plan approval (2026-12-21)**:

- A1 (approved). Three test-helper mocks name `zone_interfaces.` in a doc comment
  (`roadFactoryMock.go`, `roadPolicyServiceMock.go`, `zoneTierServiceMock.go` under
  `test/test_helpers/`). They are updated by hand to `zone_service_interfaces.`; the program
  does not touch comments.
- A2 (approved). **Six** Markdown links on five lines of the review file point into the moved
  folder (lines 184, 305, 317, 965 and two on 570, at `c4f41cda`). Their **paths** are
  repaired, wording untouched, as Batch N did for §2.9 and N19.
- A3 (owner: **correct it**). The link on review line 317 carries a line anchor
  (`roadFactory.go#L69-L77`) that was already stale before this batch. It is corrected to the
  lines that build the foothold roads in the moved file (lines 78–85 at `c4f41cda`; re-read
  after the move).

**Plan approved by the owner on 2026-12-21** after review round 1: start Phase 0 and run all
phases end to end.

## Plan review log

**Round 1, GPT-6.3 Astra, 2026-12-21: APPROVE WITH CHANGES** (no blocker; 2 high, 6 medium,
3 low). The reviewer recounted the inventory, projected the edits in memory (zero `gofmt`
differences, no import-order inversion, exactly one line over 120 columns) and confirmed that
Go 1.27.5 still resolves local identifiers in `go/parser` by default, that no bare importer
holds a conflicting local, field, label or package-level `zones`, and that the lookup switch is
equivalent. Every finding is applied:

| # | Severity | Finding | Resolution |
| --- | --- | --- | --- |
| 1 | High | The plan treated exit 1 from `wire gen` as success (taken from the handoff's trap list); goforj/wire 1.2.0 returns 0 on success. | D2 step 5: the exit code is recorded and not trusted either way. The gate is `wire diff` exit 0 plus the exact seven-line change in `wire_gen.go`. |
| 2 | High | Unstaged moves show as deletions plus untracked files; plain `git diff` omits the destinations and the new tests, and status cannot show a second edit to an already modified file. The final review could miss them. | D7: HEAD snapshot, per-phase content-hash manifests, `--untracked-files=all`, `git diff --no-index` for moved folders. Phases 1–4 use them. |
| 3 | Medium | The Phase 2 gate "status shows no provider test file" is impossible: `common_test.go` in that folder changes its import in Phase 1. | Phase 2 gate reworded: no change relative to the Phase 1 manifest, and the two `createContents*` files identical to HEAD. |
| 4 | Medium | The generator hash guard runs default editor states, which populate only Player rows, so it does not exercise the neutral lookup. | D8: a throwaway content check with distinct rows per tier, captured before and after. The hash guard is described as regression evidence for its own fixtures. |
| 5 | Medium | `assert.NotNil` on the empty list also passes for a populated result. | D4: `assert.Equal` against an empty non-nil slice; unknown and out-of-range cases run with all six lists populated. |
| 6 | Medium | The old helper is already inlined and reports `leaking param: configuration to result`; the allowed-difference rule named neither that nor the receiver diagnostic. The "copies less" claim was unproven. | D5 rewritten: stderr captured, context kept, the parameter-to-receiver change allowed. Claim removed from D3. |
| 7 | Medium | The summary script prints no per-package pairs; the review's §9 keeps a comparable Windows floor; `6312 / 8628` is 73.15716%, a hair under a literal 73.1572. | Coverage rule: exact fractions, a per-package table, the comparable figure. |
| 8 | Medium | A broad `--fix` is only checked afterwards, and status cannot reveal extra edits inside an already modified file. | D2 step 6: findings are read first; the formatter runs on explicit files only; manifests compared before and after. |
| 9 | Low | Production importers are 31, not 30: three composition files (`topologyServiceProvider.go` was missed in the handoff's count). | Inventory corrected; expected qualifier totals (106 + 94) added to the dry-run gate. |
| 10 | Low | A2 named five links; there are six (two on line 570). One carries a stale line anchor. | A2 corrected; A3 added for the owner. |
| 11 | Low | "No package under `internal/models` imports `config`" is wrong: three files of the root `models` package do. | Inventory reworded to the fact that matters. |

Also adopted from the reviewer's verified notes: the outpost scaling test uses a border-guard
multiplier other than 1 and distinguishable guard values (`newUnitTuning()` is all ones), and
native Linux verification is left to the Ubuntu CI jobs that run when the owner pushes.

## Guards that must not move

- `test/integration/testdata/generatorOutputHashes.json`: no `rmg` or `model` hash changes and
  `common_generator.GeneratorOutputVersion` is not bumped (no model field and no output changes).
  The guard runs default editor states, so it is regression evidence for its own fixtures
  only; the populated-row proof is D8.
- Every GUI golden (283 files, all outside the moved trees). No `-update` run of any kind.
- [layering_test.go](../../test/unit/architecture/dependency/layering_test.go) and its two
  allow-lists: the file is not edited. It does not name the old path (verified: no match for
  `zones`, `zone_interfaces` or `zone_services` under `test/unit/architecture/` or `cmd/`).
- `data/`, `internal/entities/template_entity/`, `internal/registry/`. The registry holds 24
  comments such as `variants.zones.layout`; they are JSON paths and are outside every file list.

## Coverage rule

Floor, compared as exact fractions and never as rounded percentages: **6312 / 8628 statements
in 72 packages** (73.1572% rounded). Expected result after every phase: **exactly
6312 / 8628 in 72 packages**. The comparable set of the review's §9 (everything except the
three panel packages Batch N linked in) is **6084 / 8123 (74.8984%)**, above its 74.4% floor,
and must stay exactly there.

Commands (the profile goes to `.agent/memories/batch-o/`, not to the repository root):

```powershell
go test -count=1 '-coverpkg=./internal/...,./app/...' '-coverprofile=.agent/memories/batch-o/coverage-<phase>.txt' ./test/unit/...
& .agent\memories\batch-n\coverage-summary.ps1 -Profile .agent\memories\batch-o\coverage-<phase>.txt -PackageList .agent\memories\batch-o\packages-baseline.txt
```

The script dedupes blocks by file and range and keeps the maximum count. It prints the total,
the MISSING baseline packages and an `EXTRA <package> covered=… total=…` line per new package.
Expected per-package numbers (reviewer-verified from the baseline profile):

| Package | Baseline | After Phase 1 | After Phase 2 and 3 |
| --- | ---: | ---: | ---: |
| `services/zones` → `services/zone_services` | 379 / 385 | 379 / 385 (EXTRA) | 379 / 385 |
| `services/zones/utils` → `services/zone_services/utils` | 77 / 77 | 77 / 77 (EXTRA) | 77 / 77 |
| `template_generator/providers` | 247 / 249 | 247 / 249 | 239 / 241 |
| `models/config` | 24 / 24 | 24 / 24 | 32 / 32 |

- Phase 1 moves no statement: exactly two MISSING and two EXTRA packages, with the EXTRA lines
  matching the table.
- Phase 2 moves the lookup's eight covered statements (the switch and `fallthrough` included)
  from `providers` to `config`. The two rows are read from `go tool cover -func` on the
  profile's `generatorConfig.go` and `mandatoryContentProvider.go` lines (every function 100%
  except `CreateContentsForZones` at its baseline 95.2%).
- Phase 3 adds tests for code that is already 100% covered, so the numbers do not move.

Any other difference is investigated before continuing.

## Inventory (verified 2026-12-21 on `c4f41cda`)

**Package files (16):**

| Folder | Package clause | Files | Edit |
| --- | --- | --- | --- |
| `internal/services/zones` | `zones` → `zone_services` | `castleFactory`, `roadFactory`, `roadPolicyScope`, `roadPolicyService`, `zoneFactory`, `zoneFactoryNeutralLike`, `zoneLabelProvider`, `zoneTierService` | clause in all 8; imports in 6 |
| `internal/services/zones/zone_interfaces` | `zone_interfaces` → `zone_service_interfaces` | six `*Interface.go` files | clause only |
| `internal/services/zones/utils` | `utils` (kept) | `misc`, `zoneCandidate` | none, moved only |

**Importers: 99 import lines in 95 Go files.** `zones` 58 lines (35 bare, 23 aliased
`zone_services`), `zone_interfaces` 34, `utils` 7. Production: **31** files (three composition
files: `providerSets.go`, `topologyServiceProvider.go` and the generated `wire_gen.go`; two
handlers, four `connection_editor` services, `previewLayoutService`, fifteen
`template_generator` files, six files of the package itself). Tests: 64 files.
Only two of the 95 carry a build tag: `internal/composition/wire_gen.go` (`!wireinject`) and
`test/integration/manualCastleReapply_integration_test.go` (`integration_test`).

**Program file list: 102 files** = the 95 importers minus `wire_gen.go` (94), plus the eight
package files that import nothing from the package (`roadPolicyScope.go`,
`zoneFactoryNeutralLike.go` and the six interface files).

**Mirrored tests:** `test/unit/internal/services/zones/` holds 39 files in the folders
`castleFactory`, `roadFactory`, `roadPolicyService`, `zoneFactory`, `zoneLabelProvider`,
`zoneTierService`, `utils/misc`, `utils/zoneCandidate`. The whole folder moves to
`test/unit/internal/services/zone_services/`. 31 of the 39 are on the program list.

**Phase 1 footprint: 116 distinct Go files** = 55 moved (16 package files, 39 tests) plus 61
edited in place (the rest of the program list, `wire_gen.go`, the three mocks).

**No other reference in code or configuration:** no Go string literal, `.golangci.yml` entry,
CI workflow or VS Code file names the old path. No identifier named `zone_service_interfaces`
exists, and nothing assigns to a variable named `zone_services` or `zone_interfaces`.

**Lookup (§2.10):** `neutralRowsForQuality(configuration, quality)` in
[mandatoryContentProvider.go](../../internal/services/template_generator/providers/mandatoryContentProvider.go)
has two callers, both in that file. `config` imports `entities/topology`, `config_inner`,
`editor_state_model`, `template_model` and `registry`; within the module `neutral_zone` depends
only on `helpers/linq` and has no path back to `config`, so the new import creates no cycle.

**Missing dedicated test files (all seven methods are 100% covered indirectly):**

- `CastleFactory.CreatePlayerSpawnCastle`, `CastleFactory.CreateAbandonedOutposts`.
- `GeneratorConfig.IsTournamentMode`, `IsCityHoldMode`, `IsSingleHeroMode`, `GetHeroSettings`,
  `GetGameEndConditions`.

## Design

### D1. The rename program (O4)

`.agent/memories/batch-o/rename/main.go`, `package main`, standard library only (`go/parser`,
`go/ast`, `go/token`). A directory whose name starts with a dot is skipped by `./...`, so the
program is invisible to build, vet, tests and lint; it runs with
`go run ./.agent/memories/batch-o/rename`.

It runs **before** the folders move, on the old paths listed in
`.agent/memories/batch-o/rename-files.txt` (one repository-relative path per line, written from
the search results, 102 lines). For each file it parses the source and collects byte-range
edits, then applies them back to front on the original bytes. It never reprints the syntax
tree, so formatting, comments and line endings are untouched.

| Edit | Rule |
| --- | --- |
| Import path | A string literal of an `ImportSpec` equal to the module path plus `/internal/services/zones`, `…/zones/zone_interfaces` or `…/zones/utils` is replaced by the matching new path. Exact match on the whole path, never a substring. |
| Redundant alias | An `ImportSpec` whose name is `zone_services` and whose path is the zones package loses the alias (the bytes from the name to the path literal). |
| Qualifier | A `SelectorExpr` whose `X` is an identifier named `zones` or `zone_interfaces`, with **no resolved object** (`ident.Obj == nil`, the parser's own scope resolution), in a file that imports the matching package **without an alias**, is renamed to `zone_services` or `zone_service_interfaces`. A local variable named `zones` resolves to an object and is skipped. |
| Package clause | `package zones` → `package zone_services` and `package zone_interfaces` → `package zone_service_interfaces`, only for files inside the two folders. |

Why the qualifier rule is sound: Go forbids one identifier in both the file block and the
package block, so in a file that imports `zones` unaliased, an unresolved `zones` can only be
the import. A shadowing local is always resolved by the parser.

Safety rails: a `-dry-run` flag prints every edit (`file:line:column old → new`) and writes
nothing; the dry-run output is saved and read before the real run. The program fails if a
listed file is missing, fails to parse, or would receive no edit, and prints per-file and total
edit counts. Expected totals, checked against the inventory: 98 import paths (99 minus
`wire_gen.go`), 23 aliases dropped, 14 package clauses, and 200 qualifiers (106 `zones.` and
94 `zone_interfaces.`, the reviewer's independent count). A different total is explained
before the real run, not after.

### D2. Order of operations in Phase 1

1. Write the file list and the program, run the dry run, read its output.
2. Run the program for real (old paths).
3. Move the folders: `internal/services/zones` → `internal/services/zone_services`, then
   `zone_services/zone_interfaces` → `zone_services/zone_service_interfaces`, then
   `test/unit/internal/services/zones` → `test/unit/internal/services/zone_services`.
4. Hand-edit the three mock doc comments (A1).
5. `wire gen ./internal/composition/...`. Wire loads with the `wireinject` tag, which excludes
   the stale `wire_gen.go`, so the stale file does not block generation. Record
   `$LASTEXITCODE` and the output; the handoff says this command exits 1 on success, the
   wire 1.2.0 source says 0, so the exit code alone decides nothing. **The gate is
   `wire diff ./internal/composition/...` with `$LASTEXITCODE` 0 and no output, plus
   `git diff -- internal/composition/wire_gen.go` showing exactly seven changed lines:** one
   import path and six `zones.` → `zone_services.` qualifiers.
6. `gofmt -l` on the changed files, `go build ./...`, then `golangci-lint run ./...`
   **without** `--fix`. Read every finding. The reviewer's projection predicts one: line 27 of
   `topology/base/topologyConnectionService.go` grows to 124 columns. If, and only if, all
   findings are `gci` or `golines` on files of the Phase 1 footprint: preview with
   `golangci-lint fmt --diff <those files>`, then run `golangci-lint fmt <those files>` on the
   explicit paths (narrower than the repository-wide auto-fix O7 allows). Take a content-hash
   manifest (D7) before and after, and confirm that only the named files changed. Any other
   finding is a defect to fix by hand, not to auto-fix.

### D3. The lookup method (O8)

In [generatorConfig.go](../../internal/models/config/generatorConfig.go), after
`GetTournamentRules`:

```go
// GetNeutralMandatoryContent returns the configured mandatory-content rows of
// the neutral tier that quality names; the highest quality addresses the Hub
// rows, and a quality that names no tier yields nil. The result is the
// configured slice itself, not a copy: callers must clone it before changing it.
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
```

The body is the private function's switch, case for case (the `exhaustive` linter needs
`QualityUnknown` listed). In the provider, `neutralRowsForQuality` and its comment are deleted
and the two calls become `configuration.GetNeutralMandatoryContent(zone.Quality)` and
`configuration.GetNeutralMandatoryContent(this.tierService.ResolveQuality(zone))`. Both
`configuration` values are addressable parameters, so the pointer method is callable on them.
The `cloneContentItems` comment keeps describing why callers clone.

Allocation reasoning, to be proven by O11: the method leaks only the **content** of `this` to
its result, so `&configuration` does not escape and the parameter stays on the stack. The old
helper is already inlined at both call sites, so no claim is made about copying less.

### D4. Tests

All under `test/unit/`, `testify` and `gofakeit` only, `t.Parallel()` first in every test and
subtest, triple-A sections, names `Test{Scenario}_{ExpectedBehavior}`, one assertion per test.

**Phase 2:** `internal/models/config/generatorConfig/getNeutralMandatoryContent_test.go`

- One table test, a named subtest per tier (Lowest, Low, Medium, High, Highest): all six lists
  are populated with distinct fuzzed rows, and the result equals that tier's list.
- `QualityUnknown` returns nil, and an out-of-range value (`neutral_zone.Quality(99)`) returns
  nil. Both run with **all six lists populated**, so falling back to some other list cannot
  pass.
- A nil list comes back nil (`assert.Nil`). An empty non-nil list comes back as exactly that:
  `assert.Equal(t, []template_model.MandatoryContentItem{}, actual)`, which fails for nil and
  for a populated result, so nil versus empty is preserved.
- Borrowed slice: the first element of the result is the same element as the configured one
  (`assert.Same` on the two element addresses).

The existing provider tests
([createContents_test.go](../../test/unit/internal/services/template_generator/providers/mandatoryContentProvider/createContents_test.go),
`createContentsForZones_test.go`) stay unchanged and must pass unchanged, including
`TestWhenHighestTierPlanExists_CopiesHubZoneRowsIntoThatNeutralZone` and
`TestWhenZeroCastleZoneStripsRules_DoesNotMutateConfiguredRows`.

**Phase 3:** seven files, no production change. Before writing each, read one existing sibling
test in the same folder and follow its helpers and assertion style.

| File | Cases |
| --- | --- |
| `…/zone_services/castleFactory/createPlayerSpawnCastle_test.go` | the object spawns the given player; it carries the given guard value; it is a spawn-type object |
| `…/zone_services/castleFactory/createAbandonedOutposts_test.go` | count 0 yields nil; count N yields N objects; the guard value is the profile's **extra-city** guard value scaled by a border-guard multiplier **other than 1**, with the profile's other guard values set to different numbers; the castle quality is the profile's extra-buildings SID |
| `…/config/generatorConfig/isTournamentMode_test.go` | rules enabled; Tournament victory condition; neither; both pointers nil |
| `…/config/generatorConfig/isCityHoldMode_test.go` | `CityHold` flag; CityHold victory condition; neither; nil conditions |
| `…/config/generatorConfig/isSingleHeroMode_test.go` | SingleHero game mode; Classic game mode |
| `…/config/generatorConfig/getHeroSettings_test.go` | single-hero mode returns 1/1/1; otherwise the configured settings |
| `…/config/generatorConfig/getGameEndConditions_test.go` | configured conditions returned; nil returns the defaults (Standard, 3, 6) |

### D5. Allocation evidence (O11)

- **Escape analysis.** `go build '-gcflags=-m' ./internal/services/template_generator/providers ./internal/models/config`
  with **stderr captured** (the compiler writes its diagnostics there), keeping the lines that
  name `mandatoryContentProvider.go` or `generatorConfig.go`. The raw output keeps its
  `file:line:column` so each diagnostic can be traced to its function; a second, normalized
  copy (positions stripped, sorted) is what gets diffed. Captured in Phase 0 and after Phase 2.
  Allowed differences, each checked against the raw output:
  - the `can inline neutralRowsForQuality`, `inlining call to neutralRowsForQuality` and
    `leaking param: configuration to result ~r0 level=0` lines of the old helper disappear;
  - `can inline (*GeneratorConfig).GetNeutralMandatoryContent`, its `inlining call to` lines
    and a receiver diagnostic (`leaking param: this to result ~r0 level=1`, or
    `leaking param content: this`) appear.

  **No new `moved to heap` and no new `escapes to heap` line** may appear, and no diagnostic of
  `CreateContents` or `CreateContentsForZones` about `configuration` may change.
- **Benchmark.** `go test '-bench=BenchmarkTemplateGenerator_Generate' '-run=xxx' '-benchmem' '-benchtime=20x' '-count=5' ./test/performance/...`
  in Phase 0, after Phase 1 and after Phase 2. Per sub-benchmark, the median `allocs/op` and
  `B/op` are compared. Any growth in `allocs/op` is investigated and explained before
  hand-back. Time is reported, not gated. No automated threshold is added.

### D6. Documentation (O6, A1, A2)

| File | Change |
| --- | --- |
| [AGENTS.md](../../AGENTS.md) §4.2.2 example 2 | the two paths and their link targets |
| [README.md](../../README.md) | tree line `zones/` → `zone_services/` (comment column kept aligned); diagram `zones.ZoneLabelProvider` → `zone_services.ZoneLabelProvider` |
| [test_observations.md](../backlog/test_observations.md) | the one path |
| [owner_findings.md](../backlog/owner_findings.md) | the O16 and O19 entries removed with their separators |
| [review](../backlog/review-gpt-6-astra-09-07.md) | §2.8 and §2.10 headings to `✅ FIXED`, a **Progress** paragraph each, row O of §9, the O16/O19 rows of §0 if they carry a status, six link paths (A2), the anchor per A3 |
| [handoff](../session-carry-forward.md) | rewritten for the closed batch; the `wire gen` trap corrected to what Phase 1 observed |
| this plan | summaries, Final Recap, Deployment Plan |

README is UTF-8 with box-drawing characters; it is edited with the editor, never round-tripped
through `Get-Content` / `Set-Content`.

### D7. Diff accounting without staging

Unstaged moves appear as deletions plus untracked files, plain `git diff` omits untracked
files, and status cannot show a second edit to a file that is already modified. So:

- **HEAD snapshot.** In Phase 0 the two folders that will move
  (`internal/services/zones`, `test/unit/internal/services/zones`) are exported from HEAD to
  `.agent/memories/batch-o/head-snapshot/` by reading each blob with `git show` through a small
  Go program (bytes exact; no `Get-Content` round trip). After Phase 1,
  `git diff --no-index` between the snapshot and the new folders shows the real content change
  of every moved file. Expected: package clauses, import paths, dropped aliases, qualifiers,
  and nothing else. The two `utils` files must be byte-identical.
- **Content-hash manifests.** A small Go program under `.agent/memories/batch-o/manifest/`
  writes `path<TAB>sha256` for every file `git ls-files` reports plus every untracked,
  non-ignored file (`git ls-files --others --exclude-standard`), sorted. One manifest per
  checkpoint: `manifest-phase0.tsv`, before and after the formatter run, and at the end of
  Phases 1, 2 and 3. Comparing two manifests lists exactly the files a step added, removed or
  changed.
- **Status.** Always `git status --short --untracked-files=all`.
- **Implementation review input.** The reviewer receives the tracked diff (`git diff`), the
  `--no-index` diff of the moved folders, and the explicit list of the eight new test files
  (one in Phase 2, seven in Phase 3) to read in full.

Both helper programs only read the repository and write under `.agent/memories/batch-o/`.

### D8. Populated-row content check (review finding 4)

A throwaway program, `.agent/memories/batch-o/contentcheck/main.go`, builds the generator
through `test_helpers.NewTemplateGenerator` (as the benchmark does) for two deterministic
configurations (Circles and Geometric Hub, eight players, advanced neutral tiers so that every
quality occurs, remote footholds on), with **six distinct populated lists**, one of which
carries a near-castle rule. It prints the generated `MandatoryContent` groups as indented JSON
and their SHA-256. Run in Phase 0, after Phase 1 and after Phase 2; the three outputs must be
byte-identical. It writes nothing outside `.agent/memories/batch-o/` and records no hash in the
repository. If it cannot reach a tier through public configuration, it says so in its output
and the gap is reported, not papered over.

## Phase 0: Baseline
Status: Complete

- [x] Record `git status --short --branch` and `git rev-parse HEAD` in
      `.agent/memories/batch-o/phase0.log`. Expected: `AD/service_renaming_work`, clean,
      nothing staged. If HEAD has moved past `c4f41cda` with Go changes, rerun the full
      baseline instead of reusing it.
- [x] `go build ./...` and `go test ./test/unit/... -count=1` on HEAD.
- [x] Write the manifest program and take `manifest-phase0.tsv`; export the HEAD snapshot (D7).
- [x] Escape-analysis "before" capture (D5) to `escape-before-raw.txt` and `escape-before.txt`.
- [x] Benchmark "before" capture (D5) to `bench-before.txt`.
- [x] Write the content-check program (D8) and capture `content-before.txt`.

### Verification Plan
- Build and unit tests exit 0.
- All capture files exist and are non-empty; the benchmark file holds five runs of each of
  the five sub-benchmarks; the content check lists a group for every tier it claims to reach.
- The snapshot holds 16 + 39 files, and `git status --short --untracked-files=all` is still
  empty (everything written so far is under the gitignored `.agent/memories/`).

### Phase Summary
Done 2026-12-21 on `c4f41cda` (`AD/service_renaming_work`, clean apart from this plan, nothing
staged; no Go difference from `d188aa9`).

- Build and unit tests exit 0.
- `manifest-phase0.tsv`: 2440 entries. HEAD snapshot: 16 + 39 files, byte-identical to the
  working tree.
- The manifest tool grew two extra subcommands (`compare`, `snapshot`), so one program under
  `.agent/memories/batch-o/manifest/` covers D7.
- Escape analysis: 189 diagnostics for the two files, 39 of them heap lines. The old helper is
  inlined at both call sites.
- Benchmark medians (allocs/op): Circles 973, Square 825, GeometricHub 800, Fractal 860,
  Tournament 232. Circles flickers between 972 and 973 from run to run in every capture.
- Content check (`contentcheck/main.go`): Circles and Geometric Hub, eight players, eight
  advanced neutral zones (each tier with and without castles), two footholds, six distinct row
  lists with near-castle rules. It prints three views per case: the generator's output,
  `CreateContentsForZones` over the generated zones (reaches Lowest to High, and the Hub in
  Geometric Hub), and a direct `CreateContents` with plans for every quality including
  Highest, Unknown and an out-of-range value. Deterministic across two runs; SHA-256
  `a0063b8e…5dee5`. The generator's own plans never contain Highest or Unknown, which is why
  the direct call exists. The program imports the zones package for the tier service, so its
  import path (one string) was updated after Phase 1.

## Phase 1: Rename the package (§2.8)
Status: Complete

- [x] Write `rename-files.txt` (102 paths) from the search results; confirm the count and that
      `wire_gen.go` is absent.
- [x] Write the program (D1). Dry run; save the output; check the totals (98 paths, 23 aliases,
      14 clauses, 106 + 94 qualifiers) and read every qualifier edit that sits in a file which
      also declares a local named `zones`.
- [x] Real run.
- [x] Move the three folders (D2 step 3).
- [x] Update the three mock comments (A1).
- [x] `wire gen ./internal/composition/...`; record its exit code; `wire diff` exit 0 and
      silent; `wire_gen.go` differs from HEAD by exactly seven lines (D2 step 5).
- [x] `gofmt -l` over the changed files: empty. `go build ./...`.
- [x] Lint without `--fix`; read the findings; format explicit files only, with a manifest
      before and after (D2 step 6).
- [x] `git diff --no-index` of the moved folders against the HEAD snapshot (D7); read it.
- [x] Benchmark capture to `bench-after-rename.txt`; content check to
      `content-after-rename.txt`; `manifest-phase1.tsv`.

### Verification Plan
- No Go file contains `internal/services/zones` (search: 0 matches). No folder named `zones`
  or `zone_interfaces` remains under `internal/services` or `test/unit/internal/services`.
- `go build ./...`, `go vet ./...`, `go test ./test/unit/... -count=1`,
  `go test ./test/... -count=1`,
  `go test -tags=integration_test ./test/integration/... -count=1` and
  `go test '-tags=integration_test,gui' ./test/integration/gui/... -count=1` all exit 0 with no
  `.failure` file.
- `go run ./cmd/testlayoutcheck .` prints `test-layout check passed`.
- `golangci-lint run ./...` prints `0 issues.` with `$LASTEXITCODE` 0 and no typecheck error.
- `wire diff ./internal/composition/...` exits 0 with no output.
- Coverage: 6312 / 8628 in 72 packages; two MISSING, two EXTRA at 379 / 385 and 77 / 77;
  comparable set 6084 / 8123 once the two renamed packages are counted under their new names.
- The `--no-index` diff holds only package clauses, import paths, dropped aliases and
  qualifiers; the two `utils` files and every file outside the program list are
  byte-identical to the snapshot.
- Manifest comparison, Phase 0 against Phase 1: 55 paths removed, 55 added, 61 changed, and
  nothing else (116 Go files in total, see Inventory). No path under `data/`,
  `internal/registry/`, `internal/entities/`, `test/integration/testdata/`, any golden
  folder, or `test/unit/architecture/` appears in the comparison.
- `git status --short --untracked-files=all` agrees with the manifest comparison, and
  `git diff --cached --stat` is empty (nothing staged).
- `content-after-rename.txt` is byte-identical to `content-before.txt`.

### Phase Summary
Done 2026-12-21. Naming only.

- **Program.** Dry run and real run agree with the predicted totals exactly: 102 files,
  98 import paths, 23 aliases dropped, 14 package clauses, 106 + 94 qualifiers. In the 34
  files with a bare `zones` import every textual `zones.` was an edit and no other `zones`
  token exists; no listed file uses a local `zones.` selector. Parser object resolution worked
  as designed, so the `go/types` fallback was not needed.
- **Moves.** Three plain folder renames; 16 + 39 files arrived, no old folder remains.
- **Wire.** `wire gen` **exited 0** and printed a success line (the handoff's "exit 1 on
  success" does not hold for goforj/wire 1.2.0 here). `wire diff` exit 0 and silent;
  `wire_gen.go` differs from HEAD by exactly seven lines.
- **Formatting.** `gofmt -l` empty. Lint without `--fix` reported the one predicted finding
  (`golines`, line 27 of `topology/base/topologyConnectionService.go`, 124 columns).
  `golangci-lint fmt` on that single file fixed it; the manifest before and after shows that
  file alone. **Deviation, by taste:** the formatter's three-line shape (`) Type {` on its own
  line) occurs 5 times in `internal` and `app`, the house shape (last parameter, `)`, result
  on one line) 274 times, so the signature was rewritten by hand to the house shape. Lint
  stays at 0.
- **Gate.** Build, vet, unit, untagged, `integration_test`, GUI (no `.failure`), layout check,
  lint 0, `wire diff`: all exit 0. Coverage 6312 / 8628 in 72 packages; MISSING the two old
  package names, EXTRA `zone_services` 379 / 385 and `zone_services/utils` 77 / 77.
- **Diff accounting.** Manifest Phase 0 → 1: 55 added, 55 removed, 61 changed, Go files only,
  none under a guarded path. `--no-index` diff of the moved folders against the snapshot:
  14 + 31 files, 126 lines each way, every added line carries a new name and every removed
  line an old one; both `utils` files and the eight untouched test files are byte-identical.
  In the 61 edited files the only changed line that is not a rename is the wrapped signature.
  No Go file contains the old path or `zone_interfaces`.
- **Evidence.** Content check byte-identical to Phase 0. Allocation medians unchanged
  (Circles 972, inside its own jitter).

## Phase 2: Public lookup on `GeneratorConfig` (§2.10)
Status: Complete

- [x] Add `GetNeutralMandatoryContent` (D3) and the `neutral_zone` import.
- [x] Update both callers; delete `neutralRowsForQuality` and its comment.
- [x] Add `getNeutralMandatoryContent_test.go` (D4).
- [x] Escape-analysis capture to `escape-after-raw.txt` and `escape-after.txt`; diff against
      the Phase 0 pair.
- [x] Benchmark capture to `bench-after-lookup.txt`; compare medians with the two earlier
      files. Content check to `content-after-lookup.txt`. `manifest-phase2.tsv`.

### Verification Plan
- `neutralRowsForQuality` has 0 matches in Go files.
- `go build ./...`; `go test ./test/unit/... -count=1` (this includes the architecture
  layering test, which must accept `config` → `neutral_zone`).
- Manifest comparison, Phase 1 against Phase 2: exactly two files changed
  (`generatorConfig.go`, `mandatoryContentProvider.go`) and one added (the new test). In
  particular nothing under
  `test/unit/internal/services/template_generator/providers/mandatoryContentProvider/` changed
  in this phase, and `git diff --stat` on its `createContents_test.go` and
  `createContentsForZones_test.go` is empty against HEAD.
- `content-after-lookup.txt` is byte-identical to `content-before.txt`: generated mandatory
  content with populated rows for every tier is unchanged.
- `go test -tags=integration_test ./test/integration/... -count=1` exits 0 (regression
  evidence for the hash guard's own fixtures).
- Escape diff shows only the allowed differences (D5). Benchmark `allocs/op` medians do not grow.
- Coverage: 6312 / 8628, with `providers` at 239 / 241 and `config` at 32 / 32. Lint 0.
  `gofmt -l` empty on the three touched or added files.

### Phase Summary
Done 2026-12-21.

- `GetNeutralMandatoryContent` sits after `GetTournamentRules` in
  [generatorConfig.go](../../internal/models/config/generatorConfig.go), exactly as D3 shows.
  `neutralRowsForQuality` and its comment are deleted. The second caller is wrapped onto two
  lines because the longer call reached 121 columns.
- New test file with six tests (one of them a five-case table). Its two private helpers sit
  **below** the tests: the `funcorder` linter requires it.
- **Escape analysis:** the normalized diff holds only the allowed lines (old helper's three
  inline lines and its `leaking param: configuration to result` gone; the method's
  `can inline`, two `inlining call to` and `leaking param: this to result ~r0 level=1` new).
  Heap lines 39 before, 39 after. The `configuration` diagnostics of both public methods are
  unchanged (`leaking param content`).
- **Benchmark** (median of 5, allocs/op, before → after rename → after lookup): Circles
  973 → 972 → 972, Square 825, GeometricHub 800, Fractal 860, Tournament 232 (the last four
  identical in all fifteen runs each). B/op identical except Circles (121407 → 121405 →
  121402, the same jitter). Time at 20 iterations is too noisy to read: the min–max ranges
  of all three captures overlap in every case.
- **Content check:** byte-identical to Phase 0.
- **Gate:** unit and `integration_test` suites exit 0, layout check passed, lint 0. Coverage
  6312 / 8628; `config` 32 / 32, `providers` 239 / 241, every function of both files at its
  baseline percentage. Manifest Phase 1 → 2: two files changed, one added. The two
  `createContents*` test files are identical to HEAD.

## Phase 3: Dedicated tests for the seven uncovered-by-name methods
Status: Complete

- [x] Two files under `test/unit/internal/services/zone_services/castleFactory/`.
- [x] Five files under `test/unit/internal/models/config/generatorConfig/`.
- [x] `manifest-phase3.tsv`.

### Verification Plan
- `go test ./test/unit/internal/services/zone_services/castleFactory/... ./test/unit/internal/models/config/generatorConfig/... -count=1`
  exits 0.
- `go run ./cmd/testlayoutcheck .` passes. Lint 0 (`paralleltest` included).
- Manifest comparison, Phase 2 against Phase 3: exactly seven files added, none changed, none
  removed.
- Coverage: 6312 / 8628.

### Phase Summary
Done 2026-12-21. Seven files, no production change.

- The tests follow their neighbours: whole-struct equality with literal game values
  (`"Spawn"`, `"default_buildings_construction"`, `"win_condition_6"`), table-driven subtests
  for the two mode predicates. The outpost tests use a hand-built profile whose primary and
  extra city values differ, and a border-guard multiplier of 1.5.
- 67 passing test and subtest lines across the two folders; layout check passed; lint 0;
  coverage 6312 / 8628.
- **Bookkeeping note:** the manifest comparison Phase 2 → 3 shows seven added files **and one
  changed**: `getNeutralMandatoryContent_test.go`. Its helpers were moved below the tests for
  `funcorder` after the Phase 2 manifest had been written. No production file changed.

## Phase 4: Final gate, review and close-out
Status: Complete

- [x] Full gate from a clean test cache: build, vet, unit with coverage, untagged `./test/...`,
      `integration_test`, `integration_test,gui`, layout check, lint, `wire diff`, `gofmt -l`,
      `go mod tidy -diff` in both modules. Log to `.agent/memories/batch-o/final-gate.log`.
- [x] Implementation review by GPT-6.3 Astra (O13) with the inputs of D7 (tracked diff, the
      `--no-index` diff of the moved folders, the eight new test files in full); apply accepted
      findings; rerun the affected part of the gate; record the review here.
- [x] Documents (D6).
- [x] Check every Markdown link that was changed resolves to an existing file.
- [x] Phase summaries, Final Recap, Deployment Plan, handoff.

### Verification Plan
- Every gate step exits 0; coverage at or above 6312 / 8628 and the comparable set at or above
  6084 / 8123; lint `0 issues.`; no `.failure` file.
- Against HEAD, `git diff --stat` is empty for `test/integration/testdata/`, every golden
  folder, `test/unit/architecture/`, `data/`, `internal/registry/` and `internal/entities/`,
  and the final manifest shows no added file there either.
- `git diff --cached --stat` is empty (nothing staged).
- Old-path search across the repository returns only historical text: this plan, the handoff's
  historical sections, and the review's O16 row wording.

### Phase Summary
Done 2026-12-21.

**Final gate** (`final-gate.log`, rerun in full after the review fixes as
`final-gate-after-review.log`): build, vet, unit with coverage, untagged `./test/...`,
`integration_test`, `integration_test,gui` (no `.failure` file), layout check, lint
(`0 issues.`), `wire diff`, `gofmt -l`, `go mod tidy -diff` in both modules: all exit 0.
Coverage **6312 / 8628 in 72 packages (73.1572%)**, comparable set **6084 / 8123 (74.8984%)**,
both exactly the baseline. Against HEAD nothing changed under `test/integration/testdata/`,
`test/unit/architecture/`, `data/`, `internal/registry/` or `internal/entities/`; the manifest
shows only Go files (and, after the documents, five Markdown files). Nothing staged.

**Implementation review, GPT-6.3 Astra, 2026-12-21: APPROVE WITH CHANGES** (no production
defect; 2 medium, 2 low). The reviewer re-projected the allowed rename edits from HEAD over all
116 Phase 1 files (zero mismatches), scanned every Go file including tagged ones for leftovers,
compared the lookup case by case, read the eight new test files in full, recomputed coverage,
and reran build, vet, unit, integration, layout, lint and `wire diff`. All findings applied:

| # | Severity | Finding | Resolution |
| --- | --- | --- | --- |
| 1 | Medium | `assert.Empty` accepts a non-nil empty slice; D4 says zero outposts yield nil. | `assert.Nil`. |
| 2 | Medium | `getGameEndConditions_test.go` pointed the configuration at `expected` itself, so an implementation that overwrote the configured value and returned it would pass. | The configuration gets its own copy. |
| 3 | Low | The fuzzed outpost count included 1, so "always one outpost" could pass intermittently. | Range 2 to 6; the test is renamed `…CountIsAboveOne…`. Count 1 is covered by the whole-struct test. |
| 4 | Low | The Phase 2 → 3 manifest shows one changed file besides the seven added. | Recorded in the Phase 3 summary. |

**Documents** (D6): AGENTS.md §4.2.2, README (tree and diagram), `test_observations.md`,
`owner_findings.md` (O16 and O19 entries removed), the review file (§2.8 and §2.10 fixed with
progress paragraphs, progress header, row O, six link paths, the anchor corrected to
`#L78-L85` per A3), the handoff. Every changed link target was checked to exist.

## Risks and open points

- **Parser object resolution is deprecated** (`ast.Object`), though still performed by default.
  If Go 1.27.5 leaves `Obj` nil for locals, the dry run shows qualifier edits on local
  variables and the compile fails loudly; the fallback is to load the packages with
  `go/types` through `golang.org/x/tools/go/packages`, which the tools module already has.
- **Windows folder moves** can fail while a file is open in the editor or `air` is watching.
  Retry after the lock clears; never fall back to copy-and-delete without checking the file
  count on both sides.
- **gopls and the editor cache** may show stale errors after the move until the workspace
  reloads. The command-line build is the authority.
- **CI path filters:** none names the old path (verified), so no workflow edit is expected.
- **Native Linux** is not available on this machine. The rename is case- and
  separator-neutral (lower-case folder names, Go import paths), and the Ubuntu CI jobs build
  and test it when the owner pushes; the Deployment Plan says to watch them.
- **Throwaway programs import `test/test_helpers` and `internal/...`.** They live under the
  module root in a dot-folder, so the `internal` rule allows it and `./...` ignores them. They
  are deleted from nowhere and committed nowhere: `.agent/memories/` is gitignored.

## Recorded for the owner, not assigned

- **`wire gen` exit code.** The handoff's trap list said it exits 1 on success. Here it exited
  0 with a success line. The handoff now says: check `wire diff`, and do not read anything
  into the `gen` exit code.
- **Formatter shape.** `golangci-lint fmt` (golines) wraps a long signature into a three-line
  shape the codebase uses 5 times against 274 for the house shape. Worth knowing before
  running the auto-fix widely: it will not match the surrounding code.
- **CRLF checkout.** The implementation reviewer noticed that
  `test/integration/testdata/generatorOutputHashes.json` and 359 files under `data/` sit in
  the working tree with CRLF line endings while their HEAD blobs use LF. Git reports no
  change (it normalizes on comparison), the files are identical to the Phase 0 manifest, and
  this batch did not touch them. It is a property of this checkout, mentioned only because a
  byte-level tool will see a difference where Git sees none.
- **Pre-existing test pattern.** `getTournamentRules_test.go` and
  `getGladiatorArenaRules_test.go` point the configuration at the `expected` value itself, the
  weakness review finding 2 fixed in the new `getGameEndConditions_test.go`. Left alone: they
  were not part of this batch.
- **Dedicated-test gaps elsewhere.** Phase 3 closed the gaps of the two files this batch
  touched. Other files were not audited for public methods without a dedicated test file.

## Final Recap

Batch O delivered review §2.8 and §2.10 with no behaviour change, plus the dedicated tests the
two touched structs were missing.

- **§2.8 (O16).** `internal/services/zones` is now `internal/services/zone_services`
  (`package zone_services`), its contracts nest at
  `internal/services/zone_services/zone_service_interfaces`, and `utils` kept its name under
  the new path. A throwaway AST program made 312 byte-range edits in 102 files (98 import
  paths, 23 redundant aliases, 14 package clauses, 200 qualifiers); 55 files moved, 61 were
  edited in place, `wire_gen.go` was regenerated (seven lines), three mock comments and one
  over-long signature were fixed by hand. The mirrored tests live under
  `test/unit/internal/services/zone_services/`.
- **§2.10 (O19).** `(*GeneratorConfig).GetNeutralMandatoryContent(quality)` replaces the
  private `neutralRowsForQuality`: same switch, same borrowed slice, documented. Both provider
  callers keep their inputs and their clone.
- **Tests.** One new file for the lookup and seven for `CreatePlayerSpawnCastle`,
  `CreateAbandonedOutposts`, `IsTournamentMode`, `IsCityHoldMode`, `IsSingleHeroMode`,
  `GetHeroSettings` and `GetGameEndConditions`.
- **Proof of "nothing else changed".** Coverage exactly 6312 / 8628 (comparable 6084 / 8123);
  lint 0; every suite green; no generator hash, golden or allow-list touched;
  populated-row content check byte-identical across all three checkpoints; no new heap line
  in escape analysis; allocations per generation unchanged.
- **Reviews.** Plan: GPT-6.3 Astra, approve with changes, 11 findings applied. Implementation:
  GPT-6.3 Astra, approve with changes, 4 test and bookkeeping findings applied, no production
  defect.
- **Not verified here:** native Linux, Steam Deck, the race detector, in-game behaviour.

Working tree at hand-back: 62 modified and 55 deleted tracked Go files, 63 untracked Go files
(55 moved, 8 new tests), five modified Markdown documents, this plan and the handoff. Nothing
staged. Scratch artifacts stay in the gitignored `.agent/memories/batch-o/`.

## Deployment Plan

1. **Review.** `git status --short --untracked-files=all` lists the footprint. For the moved
   files, stage first (step 2) and read `git diff --cached -M`: Git then shows them as renames
   with their small content change. Before staging, the same view is in
   `.agent/memories/batch-o/review/moved-folders-vs-head.diff`.
2. **Stage and commit** (owner only): `git add -A` on the branch `AD/service_renaming_work`.
   Suggested split, if two commits are wanted: the rename (everything under
   `internal/services/zone_services`, `test/unit/internal/services/zone_services` except the
   two new castle test files, the 61 edited files, `wire_gen.go`), then the lookup with all
   eight new test files and the documents. One commit is equally fine; the tree builds and
   passes at either point.
3. **Push and open the PR.** CI's Ubuntu jobs will be the first native Linux build of the
   renamed folders; watch build, unit tests and lint there. Total coverage should not move.
4. **Editor.** After pulling, reload the VS Code window (or restart gopls) so cached paths of
   the old package are dropped.
5. **After the merge:** delete this plan by the owner's document lifecycle, and start Batch P
   (§4.1, Vec2 audit) from the handoff.

No release step, no data migration and no user-visible change belong to this batch.
