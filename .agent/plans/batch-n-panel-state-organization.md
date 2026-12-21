# Batch N: panel and state organization (review §2.7, §2.9)

Move the zone-content accessors from `LayoutPanel` closures onto `drivers.State` (§2.7, O14), then
move the General, Layout and Bonuses panels into their own subpackages with private cohesive
sections behind public aliases (§2.9, O18). Behaviour, appearance and public API do not change.

Branch `AD/state_organization`, base owner HEAD `09bd0cb` (`2440fa8`, PR #54 with Batches L and
M, plus a docs-only owner note appended to `owner_findings.md` on 2026-12-20).
Review items: [§2.7, §2.9 and §9's N row](../backlog/review-gpt-6-astra-09-07.md).

## For Future Agents
As work proceeds: mark checkboxes `- [x]` as items complete; when a phase is done,
set its status to `Complete` and write its **Phase Summary** (what was done, key
decisions, anything needed to continue with zero context); run the phase's
**Verification Plan** and record the result before moving on. When all phases are
done, fill in **Final Recap** and **Deployment Plan**.

Read [AGENTS.md](../../AGENTS.md) and [the handoff](../session-carry-forward.md) first.
Batches A–M are closed; never revisit them. Raw artifacts (baselines, benchmark output,
coverage profiles, per-phase working-tree inventories) go to gitignored
`.agent/memories/batch-n/` (the owner's `air` watcher can wipe `tmp/`). The owner reviews
**once, at the end** (N14): run every phase in order, keep each phase green, and do not stop
for commits between phases. The owner may still commit on their own in between (`7aa20ff`
holds Phases 0–1); carry on from the new HEAD. Never stage, commit, stash or switch branches.
Files are moved in the working tree only (never `git mv`, it stages).

Scoping is finished and the owner confirmed the read-back (2026-12-20). Do not re-ask the
decisions below.

## Owner decisions (2026-12-20)

| ID | Decision |
| --- | --- |
| N1 | The zone/tier selector is the existing `neutral_zone.Quality` (Lowest, Low, Medium, High, and **Highest = Hub**, the generator's own mapping) plus a **separate Player accessor pair**. No new selector type. |
| N2 | Accessor names on `drivers.State`: `GetPlayerContentRows()`, `SetPlayerContentRows(rows)`, `GetNeutralContentRows(quality)`, `SetNeutralContentRows(quality, rows)`. |
| N3 | Unknown selector (`QualityUnknown` or any out-of-range value): the getter returns nil; the setter leaves the state untouched and unflagged. No `ok` results. |
| N4 | The dialog title and the player-tier flag come from a private lookup inside `layout_panel`. `NewZoneContentDialog` keeps its signature. |
| N5 | The zone-content dialog stays **live-apply** (it has no Cancel/Apply of its own). The review's flows read as: open and close with no edit; add; remove; Manage Rules Cancel changes nothing; Manage Rules Apply saves the rules; closing with X keeps edits. |
| N6 | A panel does **one** `GetStateData` and **one** `UpdateState` per call and hands the snapshot to its sections. Sections hold the driver only to open dialogs, set status, or call its clone-free scalar readers (`GetTopology`, `GetMapSize`, `GetExperimentalMapSizes`), as the panels do today. Per-frame cost stays as today. |
| N7 | General sections: `templateSection`, `heroRestrictionsSection`, `rulesSection` (two XP sliders, composes the next), `victoryConditionsSection`. |
| N8 | Layout sections: `topologySection`, `connectivitySection`, `zoneSizesSection`, `difficultySection`, `manualZoneEditSection`, `zonesSection`, `neutralTierSection` (one struct, four instances), `hubTierSection`. |
| N9 | Bonuses sections: `startBonusesSection`, `valueOverridesSection`, and one `banListSection` instantiated for items and for spells, configured by **constructor injection** (labels plus two functions: open the picker, describe a row). |
| N10 | Struct and file names are kept inside the subpackages (`general_panel.GeneralPanel` in `generalPanel.go`, and so on). |
| N11 | The Bonuses panel's pure helpers move **verbatim as private functions** beside their section. No promotion to public helpers. |
| N12 | Each panel gets mirrored **headless unit round-trip tests** for `LoadFromState` / `SaveToState`, in addition to the integration round trips. |
| N13 | `BenchmarkEditorWindow_TabCycling`: median of 5 runs before and after, recorded here. Any allocs/op growth, or more than 5% ns/op, is investigated and explained before hand-back. No automated threshold. |
| N14 | All phases run end to end; one owner review at the end. |
| N15 | Window-harness flows cover the **full flow set for all six targets** (N5's six flows × Player, Lowest, Low, Medium, High, Hub). |
| N16 | Two **new** goldens: the open Player content dialog and the Manage Rules dialog. No existing golden may move. |
| N17 | Plan and implementation reviews run on **GPT-6.3 Astra** (this replaces GPT-6.1 Sol for this batch's reviews). |
| N18 | **Coverage (decided after the plan review).** The panel round trips stay mirrored unit tests (N12), although they link the panel packages into the unit coverage denominator for the first time. The owner accepts the resulting **one-time percentage drop** (estimated 74.4% → 72–73%, no real coverage lost). The new floor is what Phase 1 measures. CI's coverage-decrease check will flag the PR; that is expected. |
| N20 | **Allocations (decided at hand-back).** `BenchmarkEditorWindow_TabCycling` gained 26 allocations per operation (+0.5%), caused by the compiler inlining small section methods that return closures. The owner chose to **leave the code clean**: no `//go:noinline` hints. |
| N19 | The broken link in [owner_findings.md](../backlog/owner_findings.md) (line 85, to `layoutPanelZones.go`) is repaired by target only, no wording change. |

Accepted assumptions (owner raised no objection):

- One plan file, §2.7 before §2.9.
- Driver accessors live in a new `stateZoneContent.go`, following the existing method-file split
  (`stateFiles.go`, `stateManualEdits.go`); tests mirror it.
- The getter returns a deep clone; the setter clones its input and goes through `UpdateState`.
- `NewZoneContentDialog` and every dialog stay untouched.
- Public API is preserved exactly: `panels.GeneralPanel`, `panels.LayoutPanel`,
  `panels.BonusesPanel` and `panels.New*Panel` with identical signatures, including
  `NewLayoutPanel`'s `previewHandler` parameter (stored, never read today; kept as is).
  [window.go](../../app/gui/editor/window.go) and
  [editorState_integration_test.go](../../test/integration/editorState_integration_test.go)
  need no edit, which is the compatibility proof. The three forwarding constructors in
  `panels/types.go` get **no dedicated unit test**: one would link `PreviewPanel`'s 84 uncovered
  statements for three one-line functions.
- One private section struct per file, no section interface, each panel keeps its own scroll
  list, and the two `ScrollPosition` test exports move with their structs.
- `PreviewPanel`, `IPanel`, `Tab` and the `Window` save/load loop are unchanged.
- New GUI flows drive the real window and assert through `CurrentState()`. No new
  `*_testexports.go` accessor unless a flow proves impossible without one; in that case stop
  and ask. Helpers inside `test/test_helpers/integration_common` are not test exports.
- Lint stays at 0. Native Linux, Steam Deck and the race detector are unavailable. No in-game
  result is claimed.

## Plan review log

**Round 1, GPT-6.3 Astra, 2026-12-20: REJECT as written** (1 blocker, 3 high, 6 medium, 1 low).
The architecture, accessor API, section ownership, aliases and test placement were verified
against the code and found sound. Every finding is applied:

| # | Severity | Finding | Resolution |
| --- | --- | --- | --- |
| 1 | Blocker | The first unit test importing `app/gui/panels` links about 546 statements into the coverage denominator; headless tests reach about 190, so the "percentage must not drop" gate could not be met. | Owner decision N18. Two-number coverage rule in "Coverage rule" below. |
| 2 | High | The host's X is a raw `material.Clickable` with no button semantics; label addressing cannot reach it, and `CloseTopDialog()` bypasses the handler. | D8: measured point in `handlerCoordinates.go`. |
| 3 | High | §2.9 asks for integration round trips per section; the plan only had unit round trips plus an event-routing audit. The production validator clears inactive neutral counts, the unit mock does not. | D8: real-handler round trips in a new integration file, with the section matrix. |
| 4 | High | The Layout list has **one** child, so every tier button is always laid out, and Gio's semantic bounds are not clipped by ancestors. The "only visible children" premise was wrong. | D8: collect all matches, sort by Y, scroll the target into the viewport, re-acquire, click. |
| 5 | Medium | `checkMoreMapSizes.Update(gtx)` is polled inside the map-size row, and `updateConditionOptions` runs after the victory dropdown laid out; both would change if moved to a pre-layout pass. The template section needs the current map size. | D3, D4, N6 refinement. |
| 6 | Medium | Bonuses polls four adds, then four removes; a single per-section `handleClicks` cannot reproduce that. Pools must also be resized on load. The plan's aliasing note was inaccurate. | D6. Note corrected. |
| 7 | Medium | Manage Rules flows lacked a specified observable edit; Apply updates the dialog row, and the parent must render again before the state changes. | D8. |
| 8 | Medium | None of the 36 flows exercises "Reset to default", the only consumer of the player-tier flag. | D8: six Reset tests. |
| 9 | Medium | Tab clicks and scrolls auto-verify snapshots, so `-update` could write more than two goldens. | D8 and Phase 1 procedure. |
| 10 | Medium | Artifact folder must exist before the coverage profile is written; Phase 1 cannot test APIs that do not exist yet; `git diff --stat` cannot isolate a phase without commits; the final gate lacked the combined tagged run and a re-run after review fixes. | Phases 0, 1, 2, 6. |
| 11 | Low | More Markdown references to the moved files than D9 listed. | D9. |

Also adopted from the reviewer's verified notes: the quality `switch` lists `QualityUnknown`
explicitly (the `exhaustive` linter is on), and the isolation tests mutate nested `Rules`
elements and pointed-to values, not only outer row fields.

**Round 2, GPT-6.3 Astra, 2026-12-20: APPROVE WITH CHANGES** (no architectural blocker; 2 high,
4 medium, 1 low; no question for the owner). Round-1 findings 2, 3, 5–9 were confirmed
complete; 1, 4, 10 and 11 were partial and are completed by the changes below. All applied:

| # | Severity | Finding | Resolution |
| --- | --- | --- | --- |
| 1 | High | "Deduplicate by key" is ambiguous: keep-first gives 237 covered, keep-last 661, maximum 5985 on the same profile. | Coverage rule: exact algorithm, frozen package list, end-of-Phase-1 floor. |
| 2 | High | Moving a panel's tests also changes the import path; the gate allowed only folder, package clause and qualifier, and a test left on the parent import would stay green. | D8 "Moving a panel's unit tests"; Phases 3–5. |
| 3 | Medium | The existing helpers filter matches by centre-inside-rectangle, so a viewport-bounded search still loses offscreen tier buttons. | D8: enumerate by label and X range only. |
| 4 | Medium | Setup (topology, advanced mode) already flags the document, so the open-without-edit flow could not tell a harmless open from a dirtying one; empty lists cannot expose mis-routing. | D8: save first, require a clean flag, distinct populated fixtures. |
| 5 | Medium | A status listing cannot detect a later change to an already modified or untracked file. | D8 "Phase evidence": content hashes and a Phase 1 copy of the tests. |
| 6 | Medium | Layout's conditional rows and the caption have evaluation points as delicate as General's. | D5 "Evaluation points". |
| 7 | Low | This plan's own Inventory links break with the move. | D9. |

The reviewer also confirmed the test placement and tagging (untagged production-API round
trips, `integration_test` for the window flows, `integration_test && gui` for the goldens) and
that the phase-by-phase package moves stay buildable.

**Implementation review, GPT-6.3 Astra, 2026-12-20: APPROVE WITH FINDINGS.** No behavioural
difference found in General, Layout or Bonuses, nor in the driver accessors; build and vet
clean under the three tag sets; the moved unit tests match their originals apart from the
import path and qualifier. Three medium findings, all about test strength, all applied:

| # | Finding | Resolution |
| --- | --- | --- |
| 1 | The Bonuses event tests settled an extra frame, and every frame saves all panels, so a missing immediate save could not fail them. | `BonusesAndBansTabHandler.Unsettled()` ends an action on the frame that consumes its last click; seven "at once" tests read the state there. With `onChanged()` removed from the three section files all seven fail. |
| 2 | The Manage Rules Cancel flow would also pass if Cancel stopped closing the dialog. | `ContentRulesHandler.Apply` and `Cancel` now fail the test unless a zone content dialog is on top again. |
| 3 | The removal flow checked only the list and its length, not which row left. | The fixture holds two rows per tier; the test compares the whole expected snapshot with the first row removed. |

The stale cross-reference in `generalPanel_testexports.go` was reworded.

## Coverage rule (N18)

`-coverpkg=./internal/...,./app/...` counts only packages linked into a unit-test binary. No
unit test imports `app/gui/panels` today, so its statements are absent from the denominator
(the Batch M profile has no panel line). Batch N therefore reports two numbers at every gate:

1. **Comparable coverage**: statements of the packages present in the Phase 0 profile only.
   Neither its covered statements nor its percentage may fall below Phase 0.
2. **Total coverage**: everything linked, panels included. Phase 1 sets the new floor (N18);
   later phases may not fall below it. It should rise slightly once the tests stop importing
   the old `panels` package, because `PreviewPanel` leaves the denominator again.

How to compute them (the merged profile repeats a block once per test binary, with different
counts, so the method matters: on the Batch M profile "keep first" gives 237 covered, "keep
last" 661, and only the maximum gives the true 5985 / 8047):

- Key each block by full source file name plus its start and end position. Duplicate keys must
  carry the same statement count; keep the **maximum** execution count.
- Sum each unique block's statement count once; it is covered when that maximum is positive.
- Compare unrounded ratios and record covered and total statement counts.
- The comparable set is a **frozen list of exact package import paths** taken from the Phase 0
  profile, not path prefixes. A baseline package missing from a later profile is reported.
- The Phase 1 floor is the measurement at the **end** of Phase 1, not the intermediate one taken
  after the first panel test.

Expected shape: Phase 1 adds the old `panels` package (Preview included) to the total; Phases
3 and 4 add `general_panel` and `layout_panel` beside it; in Phase 5 the old package leaves the
total once no unit test imports it.

## Inventory (verified 2026-12-20)

**Zone-content access today.**
`layoutPanelZones.go` (now [zonesSection.go](../../app/gui/panels/layout_panel/zonesSection.go)) `handleZoneContentDialogClicks`
is an exclusive `switch` over six buttons. Each case passes a title, an `isPlayerTier` flag and
an inline getter/setter pair to `openZoneContentDialog`, which reads through
`state.GetStateData()` and writes through `state.UpdateState`.

| Button | Title | Player flag | State field |
| --- | --- | --- | --- |
| `btnPlayerContent` | `Zone Content: Player` | true | `PlayerZoneContentRows` |
| `btnLowestContent` | `Zone Content: Lowest Neutral` | false | `LowestNeutralContentRows` |
| `btnLowContent` | `Zone Content: Low Neutral` | false | `LowNeutralContentRows` |
| `btnMedContent` | `Zone Content: Medium Neutral` | false | `MediumNeutralContentRows` |
| `btnHighContent` | `Zone Content: High Neutral` | false | `HighNeutralContentRows` |
| `btnHubContent` | `Zone Content: Hub` | false | `HubZoneContentRows` |

**The dialog.** [zoneContentDialog.go](../../app/gui/dialogs/zoneContentDialog.go) calls
`onApply` at the end of **every** `Body` frame (`persist`). It has a "Reset to default" button
(Player restores the seeded defaults, every other tier clears) and six sections with "+ Add",
and per row "Duplicate", "Remove", "Manage Rules". It closes only through the host's X, which
is a raw `material.Clickable` without button semantics
([dialogHost.go](../../app/gui/drivers/dialogHost.go)).
[ruleDialog.go](../../app/gui/dialogs/ruleDialog.go) (Manage Rules) has "+ Add / update",
per-rule "Remove", "Cancel" and "Apply"; Apply updates the captured dialog row, and the content
dialog persists it on its next frame.

**Driver.** [state.go](../../app/gui/drivers/state.go) `UpdateState` clones, runs the update,
validates, applies mode transitions, flags the document unsaved when the state differs from the
last generation's snapshot, and notes transitions. `GetStateData` returns a deep clone;
`CloneWithoutManualEdits` deep-clones all six row lists as well. In the **live model**
`CloneZoneContentRows` returns nil for an empty input, so nil and empty rows are not
distinguished there; the persistence boundary keeps its own explicit-empty handling for Player
rows and is not touched.

**Panels.** `generalPanel.go` (136 statements, now [general_panel](../../app/gui/panels/general_panel/generalPanel.go)),
`layoutPanel.go` with `layoutPanelTopology.go` and `layoutPanelZones.go` (155 together, now
[layout_panel](../../app/gui/panels/layout_panel/layoutPanel.go)),
`bonusesPanel.go` (171, now [bonuses_panel](../../app/gui/panels/bonuses_panel/bonusesPanel.go)) and
[previewPanel.go](../../app/gui/panels/previewPanel.go) (84). Every panel does one
`UpdateState` per `SaveToState`, and `Window.save` calls all three on every frame.
Constructors and load/save need no Gio context. The Layout panel's list has a single child
(the whole two-column split), so all tier sections are laid out whenever advanced mode is on.

**Importers of `app/gui/panels`:** [window.go](../../app/gui/editor/window.go) and
[editorState_integration_test.go](../../test/integration/editorState_integration_test.go)
(`panels.NewGeneralPanel`, `panels.NewLayoutPanel`, `panels.NewBonusesPanel`,
`panels.NewPreviewPanel`, `panels.PreviewPanel`). Nothing else.

**Test exports.** `GeneralPanel.ScrollPosition` and `LayoutPanel.ScrollPosition`
(`*_testexports.go`), consumed through `Window.SelectedPanelScrollPosition`, which type-asserts
the selected tab's panel to a local `scrollablePanel` interface. Moving the methods with their
structs keeps that working unchanged.

**Existing tests.** No unit test folder exists for any panel. The window harness
(`integration_common`) drives General (map sizes, player count, victory, condition rule, game
mode), Layout (topology, roads, advanced toggle, border guard, zone editor) and Bonuses (ban
item, ban spell, override, remove). No window flow opens the zone-content dialog; one
dialog-direct test does
([contentRuleDialogs_integration_test.go](../../test/integration/gui/contentRuleDialogs_integration_test.go)).
[bonusesPersistence_integration_test.go](../../test/integration/gui/bonusesPersistence_integration_test.go)
compares bans and overrides but not start bonuses. Goldens: 281 under
`test/test_helpers/integration_common/snapshot/__snapshots__/`.

**Gates that see the move.** `depguard` and
[dependency_test.go](../../test/unit/architecture/dependency/dependency_test.go) scan all of
`app/` by path, so the subpackages inherit the same rules. `cmd/testlayoutcheck` matches
test-export names across the whole tree: none of the four new accessor names collides with an
existing export. No provider set or constructor signature changes, so Wire is checked
(`wire diff`), not regenerated.

## Design

### D1. Driver accessors (§2.7)

New file `app/gui/drivers/stateZoneContent.go`, methods on `State`:

```go
func (this *State) GetPlayerContentRows() []editor_state_model.ZoneContentRow
func (this *State) SetPlayerContentRows(rows []editor_state_model.ZoneContentRow)
func (this *State) GetNeutralContentRows(quality neutral_zone.Quality) []editor_state_model.ZoneContentRow
func (this *State) SetNeutralContentRows(quality neutral_zone.Quality, rows []editor_state_model.ZoneContentRow)
```

- One private helper maps a quality to the address of its row list on a given
  `*editor_state_model.EditorState` and returns nil otherwise: Lowest, Low, Medium, High to
  their neutral lists, **Highest to `HubZoneContentRows`**, `QualityUnknown` and the default
  branch to nil (all cases listed, for `exhaustive`). Getter and setter share it, so the
  mapping exists once.
- Getters read from a private clone of the current state (the settings-only clone is enough:
  it deep-clones the six lists) and return that clone's slice. Nothing retained is exposed.
- Setters return before touching the state on an unknown quality (N3); no button can produce
  one, so nothing reachable changes. Otherwise they deep-clone the input with
  `editor_state_model.CloneZoneContentRows` and assign it inside `UpdateState`, so validation,
  mode transitions, the unsaved flag and the transition notes are exactly the existing path.
- The driver adds no content composition, defaults or generation policy.
- Cost: the dialog calls the setter every frame while it is open, so one extra row-list clone
  per frame in that state only. Not on the idle-frame path.

`LayoutPanel` then drops the six closure pairs and `openZoneContentDialog(get, set)`.

### D2. Layout's private title lookup (N4)

One private struct in `layout_panel`, `zoneContentOpener`, owned by the panel and handed to the
sections that own a content button. It holds the driver and the content-rule handler and
offers `openPlayer()` and `openNeutral(quality)`. It contains the only title table
(the six titles above, verbatim) and passes `isPlayerTier` (true for Player only).
The `onApply` callbacks it gives the dialog call `SetPlayerContentRows` /
`SetNeutralContentRows(quality, …)`.

In Phase 2 the same logic first lands as private methods on the not-yet-moved `LayoutPanel`
(replacing the closures in place); Phase 4 lifts it into `zoneContentOpener`.

### D3. Section contract (convention, no interface)

Each section is a private struct in its own file, allocated once in the panel constructor and
held by pointer, so widget addresses are stable for the life of the panel (frame-to-frame
widget identity). Methods, all private, receiver `this`:

- `load(settings *editor_state_model.EditorState)` and `save(settings *editor_state_model.EditorState)`.
  `settings` is the panel's snapshot (load) or the `UpdateState` candidate (save); a section
  never retains it.
- `getWidget(theme *material.Theme) layout.Widget`, returning exactly the section widget the
  panel builds today.
- Explicit **button** clicks are polled by the panel before its list is laid out, through
  click methods on the sections that own buttons. Polls that today happen **inside** the layout
  pass (`checkMoreMapSizes.Update(gtx)`, the dropdowns' `WasUpdated`) stay exactly where they
  are in that pass.
- Multi-instance structs take their own values from their parent instead of the whole state:
  `neutralTierSection.load(noCastle, withCastle, castlesPerZone int)` with a matching read-back,
  and `banListSection.load(entries []config.BanEntry)` with a matching read-back. The parent
  writes the twelve per-tier fields and the two ban lists explicitly, as today.

Slider ranges, normalisation calls, labels, label widths and widget order are moved verbatim.

### D4. `general_panel`

| File | Struct | Owns |
| --- | --- | --- |
| `generalPanel.go` | `GeneralPanel` | sections, `scroll`, `state`; `NewGeneralPanel`, `GetPanelWidget`, `LoadFromState`, `SaveToState` |
| `templateSection.go` | `templateSection` | `templateName`, `playerCount`, `mapSizeSelector`, `checkMoreMapSizes`; map-size selector refresh; the allowed-player-count rule |
| `heroRestrictionsSection.go` | `heroRestrictionsSection` | `gameMode`, hero min/max/increment; single-hero hiding |
| `rulesSection.go` | `rulesSection` | two XP sliders; composes `victoryConditionsSection` |
| `victoryConditionsSection.go` | `victoryConditionsSection` | `victorySelector`, every condition checkbox and slider, tournament options, `updateConditionOptions`, the unknown-victory status |
| `generalPanel_testexports.go` | | `ScrollPosition` (tag `integration_test`) |

Coordination kept identical to today:

- `SaveToState` runs template, hero restrictions, rules (which saves the conditions), and
  **then** the template section's allowed-player-count correction, inside one `UpdateState`.
  That last step reads `settings.IsEffectiveTournament()` after the conditions were written and
  writes the corrected count back to both the state and the slider.
- The player-count row is disabled while the count is locked. The lock is evaluated when the
  split widget invokes the template column builder, which is when it is evaluated today; the
  panel passes the lock into the template section's widget builder at that moment.
- The map-size row keeps polling `checkMoreMapSizes.Update(gtx)` inside the row, before the
  checkbox lays itself out, and then refreshes and reselects with the driver's `GetMapSize()`.
  The template section holds the driver for that reader and for `GetExperimentalMapSizes()` in
  its constructor (N6).
- The tournament or non-tournament children are chosen when the conditions widget is built,
  before the victory dropdown lays out; `updateConditionOptions()` runs inside the widget,
  where `WasUpdated` is read today. Neither moves.
- `HeroCountMax` is clamped to at least `HeroCountMin`, `CityHold` and `Tournament` are forced
  on by their victory conditions: unchanged expressions.

### D5. `layout_panel`

| File | Struct | Owns |
| --- | --- | --- |
| `layoutPanel.go` | `LayoutPanel` | sections, `scroll`, `state`, the three handlers; constructor, `GetPanelWidget`, `LoadFromState`, `SaveToState` |
| `topologySection.go` | `topologySection` | topology dropdown, description caption, current descriptor |
| `connectivitySection.go` | `connectivitySection` | roads, portals (+ max), isolation, match factions, footholds (+ count), outposts (+ count) |
| `zoneSizesSection.go` | `zoneSizesSection` | player, neutral and hub size sliders (hub only when the state's topology uses a hub) |
| `difficultySection.go` | `difficultySection` | the five "Difficulty & Density" sliders |
| `manualZoneEditSection.go` | `manualZoneEditSection` | "Manual zone editor..." button and its click handler |
| `zonesSection.go` | `zonesSection` | player castle sliders, player content button, advanced toggle, simple neutral sliders; composes four tiers and the hub; maps the twelve per-tier fields |
| `neutralTierSection.go` | `neutralTierSection` | no-castle, with-castle, castles-per-zone sliders and the content button of one tier; knows its title and `neutral_zone.Quality` |
| `hubTierSection.go` | `hubTierSection` | hub castles slider and hub content button (only when the topology uses a hub) |
| `zoneContentOpener.go` | `zoneContentOpener` | D2 |
| `layoutPanel_testexports.go` | | `ScrollPosition` (tag `integration_test`) |

Click handling keeps its order and exclusivity: the manual-editor button is polled first, then
the content buttons in today's order (Player, Lowest, Low, Medium, High, Hub), stopping at the
first one that fired, all before the list is laid out. Hidden controls keep saving their
values, as today.

Evaluation points that must not move (`Window` saves before the frame's widget input is
processed, so moving any of these shifts a row by one frame):

- The topology caption reads the **live dropdown** inside its caption closure, after the
  dropdown processed its input.
- The portal, foothold and outpost sliders, and the simple/advanced branch, are decided inside
  their existing row closures, after the controlling checkbox laid out.
- Both Hub conditions (hub size slider, Hub tier section) read the **driver's** topology
  through `state.GetTopology()`, never the newly selected dropdown value.
- None of these is precomputed while constructing sections or assembling the frame.

### D6. `bonuses_panel`

| File | Struct | Owns |
| --- | --- | --- |
| `bonusesPanel.go` | `BonusesPanel` | sections, `scroll`, `state`, `handler`; constructor, `GetPanelWidget`, `LoadFromState`, `SaveToState` |
| `startBonusesSection.go` | `startBonusesSection` | bonus entries, add and remove buttons, the bonus picker; `bonusDisplayName`, `bonusReceiverLabel`, `bonusDotColor` |
| `valueOverridesSection.go` | `valueOverridesSection` | override entries, add and remove buttons, the override picker; `overrideSid`, `appendUniqueOverrides` |
| `banListSection.go` | `banListSection` | SID list, add and remove buttons; `appendUnique`, `getBanSids`, `createBanEntries` |
| `banListOptions.go` | `banListOptions` | the injected configuration (N9): section title, add label, empty label, `openPicker`, `describe`. Data only |
| `entryRow.go` | | the shared row widget and the clickable-pool helpers (`clickedIndex`, `resizeClickables`), functions only |

The items instance is configured with `NewItemPickerDialog("Ban Items", …)`,
`GetBannedItemLabel` and `banCategoryColor`; the spells instance with `NewSpellPickerDialog`,
`GetSpellNameAndSchool` and `GetSpellSchoolColorFromDisplayName`. Labels are verbatim.

Kept identical to today:

- **Two polling passes**, driven by the panel before it builds the frame's widgets: the four
  add buttons (bonus, item, spell, override), then the four remove pools (bonus, item, spell,
  override). Each section therefore exposes an add poll and a remove poll, not one combined
  method.
- Each section resizes its remove-button pool **on load and after every mutation**, with the
  existing `resizeClickables`, so a populated file never indexes past the pool.
- Every mutation and every picker callback calls the panel's `SaveToState` synchronously,
  through an `onChanged` callback given to the section.
- The capacity-limited removal expression (`append(list[:index:index], list[index+1:]...)`)
  and the append helpers are moved unchanged.
- `SaveToState` hands the sections' slices to the state candidate without cloning. Production
  validation clones its input, so the retained state does not alias them. Unchanged.

### D7. `panels/types.go`

```go
type (
	GeneralPanel = general_panel.GeneralPanel
	LayoutPanel  = layout_panel.LayoutPanel
	BonusesPanel = bonuses_panel.BonusesPanel
)
```

plus `NewGeneralPanel`, `NewLayoutPanel`, `NewBonusesPanel` forwarding to the subpackages with
today's signatures and return types. `previewPanel.go` stays where it is. The subpackages never
import `panels`.

### D8. Tests

**Section verification matrix.** Filled in during Phase 1 and kept in its Phase Summary: one row
per section (fifteen), with columns for the headless unit round trip, the real-handler
integration round trip, and the event-routing flow. Sections without persisted state
(`manualZoneEditSection`) are marked event-only. Every cell names the test that covers it.

**Unit: driver accessors (Phase 2).** `test/unit/app/gui/drivers/stateZoneContent/` with
`getPlayerContentRows_test.go`, `setPlayerContentRows_test.go`,
`getNeutralContentRows_test.go`, `setNeutralContentRows_test.go`. Cases: Player and each of the
five qualities reach their own list (named subtests); the other five lists are unchanged; nil
and empty input clear the list; mutating the input after a set, or the output of a get, does not
reach the state, including nested `Rules` elements and the values their pointers reach; an
identical set after a generation leaves the document saved and a different one flags it;
`QualityUnknown` and an out-of-range value return nil, change nothing and flag nothing.

**Unit: panel round trips (Phase 1, N12).** `test/unit/app/gui/panels/<panelFile>/` against the
current structs, with `new<Panel>_test.go`, `loadFromState_test.go`, `saveToState_test.go`;
moved under `<panel_package>/<panelFile>/` in Phases 3–5. Built on `TemplateHandlerMock`. Per
section: values loaded by the constructor survive a later state change and come back on
`SaveToState`; values loaded by `LoadFromState` do the same. Plus the cross-section rules:
tournament locks the player count at two, hero max is raised to hero min, Hold City forces
`CityHold`, an unknown victory condition falls back to Standard and sets the status. Values are
picked so the float32 slider round trip is exact.

**Integration: real-handler round trips (Phase 1).** New **untagged** file
`test/integration/panelSections_integration_test.go`, production API only
(`composition.InitializeGuiHandler()`, `drivers.NewUIState`, `UpdateState`, the three public
panel constructors, `LoadFromState`, `SaveToState`, `GetStateData`), following the untagged
precedent `editorStateRoundTrip_integration_test.go`. It must not reuse the gated
`newEditorSession()` helper or the driver's `LoadStateFromFile` / `SaveStateToFile` test
exports. `editorState_integration_test.go` stays untouched. For every section with persisted
state: put the values into the state through the real handler, refresh the panels, run the next
frame's save, compare. Separate simple and advanced neutral fixtures (the production validator
clears the inactive counts), values that differ across all four tiers, Hub settings, both XP
sliders, and start bonuses.

**Window harness (`integration_common`).**

- `LayoutAndZonesTabHandler` gains `OpenPlayerZoneContent()` and
  `OpenNeutralZoneContent(quality)`, returning a new `ZoneContentHandler` (add, remove, reset,
  open Manage Rules, add or update a rule, Cancel, Apply, close).
- A runner helper returns **all** rectangles of a button label. The tier and Hub buttons share
  one label and are always laid out, with unclipped bounds. Enumeration filters by the exact
  label and the right column's **X range only**; Y is not constrained to the window or the
  viewport (the existing helpers filter by centre-inside-rectangle and would lose offscreen
  matches). The handler enables advanced mode only when it is not already on, settles a frame,
  collects the matches, asserts the expected count (four, or five with a hub topology) and
  sorts by Y. A separate, measured visible-panel rectangle decides only whether the chosen
  centre can be clicked: scroll until it is inside (reading the real list offset, failing on no
  progress), enumerate and sort again, then click. `TopDialogTitle` confirms the routing.
- Repeated labels inside the dialog ("+ Add", "Remove", "Manage Rules") are addressed by index
  within the dialog's rectangle.
- The header X is clicked at a measured point inside the centred 640×560 modal, stored in
  `handlerCoordinates.go`: verify the title first, click, advance a frame, assert the modal
  closed. `CloseTopDialog()` is not a substitute.

**Flows (N15), GPU-free, tag `integration_test`,**
`test/integration/zoneContentDialog_integration_test.go`: N5's six flows for each of the six
targets. Each asserts the target's row list through `CurrentState()` and that the other five
lists did not change. The Hub flows select Geometric Hub first; the tier and Hub flows enable
advanced zone control.

The open-without-edit flow needs a clean document, because selecting a topology or enabling
advanced mode already flags it: finish the setup, let regeneration settle, save the editor
state into `t.TempDir()` through the runner, require `IsUnsaved() == false`, capture the six
lists, open and close through the real controls, then compare the lists and the flag. For
routing sensitivity, at least one open-without-edit case per target starts from a **distinct,
populated** list for that target (loaded from a state file prepared in the test's temp folder),
since five empty neutral lists cannot expose a getter wired to the wrong tier.

Manage Rules flows use the first default Player mine, or a newly added
neutral mine, after requiring that the row has no "Distance to road" rule; "+ Add / update"
with its default selection then adds Distance to road = Next To. Cancel and Apply both advance
through the resumed parent frame before comparing, and assert the exact rule lists (the
existing rules are preserved).

**Reset tests (six).** After an edit, "Reset to default" restores the seeded defaults for
Player and clears the list for each neutral tier and the Hub; the other lists are unchanged.
This is the only check of the player-tier flag.

**Goldens (N16), tags `integration_test && gui`,**
`test/integration/gui/zoneContentDialogSnapshot_integration_test.go`: the open Player content
dialog and the Manage Rules dialog, each backed by a state assertion. Build the handler (which
installs the standard masks), do all setup and tab selection **before** arming snapshots, then
verify exactly the two settled modal frames.

**Event routing.** One window flow for every section the matrix shows without one (expected:
zone sizes, rules XP sliders, start bonuses add and remove).

Characterisation first: Phase 1 writes everything above that uses **existing** API against the
unchanged production code. Phases 2–5 keep it green.

Moving a panel's unit tests (Phases 3–5): the folder moves beneath the implementation
subpackage; the production **import path** and its package qualifier change (including any
explicitly named panel type); the `<panelFile>_test` package clause stays, because the
implementation file name is unchanged. Fixtures, cases, assertions and expectations are
verbatim. Each moved test must import its **child** package: the forwarders still exist, so a
test left on the parent import would stay green while keeping Preview in the denominator.

Phase evidence without commits: a status listing cannot show a later edit to a file that is
already modified or untracked. Each phase therefore records, beside its
`git status --short --untracked-files=all` listing, a content hash of every Batch N source and
test file (untracked ones included), and Phase 1 keeps a copy of the panel unit tests in the
artifact folder. Phases are compared by path and hash, leaving out this plan and the ignored
artifacts.

### D9. Documentation

- README tree line for `panels/`.
- [test_observations.md](../backlog/test_observations.md): panel paths, what stays Gio-only,
  the private helpers, the driver accessors.
- Memories (gitignored, local): `ui-layout-panel`, `gui-and-tests` (the `processClicks`
  reference), `tooling-and-shell` (the gofmt-unclean file list names `layoutPanelZones.go`, and
  the coverage level).
- Review document: §2.7 and §2.9 marks, §9's N row, the header line, and the evidence links to
  the moved panel files elsewhere in the document (repair by target only; no closed batch is
  reworded).
- [owner_findings.md](../backlog/owner_findings.md) line 85: link target only (N19).
- This plan's own Inventory links to the five deleted production files: repaired at close-out
  to the replacement files, keeping the historical descriptions.
- A tree-wide search for Markdown links to the deleted files before hand-back. Archived Batch L
  lint reports and commit inventories under the memories are evidence and stay as they are.
- The handoff.

## Phase 0: Baseline
Status: Complete

- [x] Create `.agent/memories/batch-n/baseline/` first (Go does not create the profile's parent).
- [x] `git status --short --untracked-files=all`, branch and HEAD recorded; `go version`,
  `go env GOFLAGS` (must be empty).
- [x] `golangci-lint cache clean`.
- [x] `go build ./...`; `go vet ./...` with no tag, with `-tags=integration_test`, and with
  `-tags='integration_test,gui'`.
- [x] Coverage: `go test -count=1 '-coverpkg=./internal/...,./app/...' '-coverprofile=.agent/memories/batch-n/baseline/coverage.txt' ./test/unit/...`,
  then `go tool cover '-func=…'` saved beside it. Record total, covered and total statements
  (deduplicated), and the list of packages in the profile (the comparable set).
- [x] `go test ./test/... -count=1`; `go test -tags=integration_test ./test/integration/... -count=1`;
  `go test -tags='integration_test,gui' ./test/integration/... -count=1` (count `.failure` files).
- [x] GPU-free benchmarks: `go test '-bench=.' '-run=xxx' ./test/performance/... '-benchtime=20x' '-timeout=120s'`.
- [x] TabCycling (N13): `go test -tags='integration_test,gui' '-bench=BenchmarkEditorWindow_TabCycling' '-run=xxx' '-benchmem' '-count=5' ./test/performance/... '-benchtime=20x' '-timeout=300s'`;
  record the five results and the medians of ns/op, B/op and allocs/op.
- [x] `go run ./cmd/testlayoutcheck .`; `gofmt -l` on `app`, `internal`, `cmd`, `test` (record the
  files that are already listed at HEAD; never `gofmt -w` them);
  `wire diff ./internal/composition/...`.
- [x] `golangci-lint run ./... --issues-exit-code=0`, check `$LASTEXITCODE` and for `level=error`.

### Verification Plan
- Every command exits 0; lint 0 issues; 0 `.failure` files; `wire diff` empty. Record the
  numbers in the Phase Summary. Expected coverage 74.38% (5985 / 8047); a different denominator
  with no code change means a toolchain shift (Go is 1.27.5 here) and is recorded, not fixed.
- A red baseline stops the batch: report it to the owner before any edit.

### Phase Summary
Run 2026-12-20 on Windows/amd64, Go 1.27.5, `GOFLAGS` empty, HEAD `09bd0cb`, working tree clean
apart from this plan. Artifacts in `.agent/memories/batch-n/baseline/`.

- Build and `go vet` × 3: clean.
- **Coverage: 74.3787% (5986 / 8048), 67 packages** by the coverage rule's method
  (`.agent/memories/batch-n/coverage-summary.ps1`, which reproduces Batch M's 5985 / 8047 on the
  old profile). One more statement than Batch M's end state with no code change (toolchain).
  `go tool cover -func` prints 74.3%. The frozen comparable set is `baseline/packages.txt`; no
  `app/gui/panels` package is in it.
- `go test ./test/...` 193 packages ok; tagged integration ok; tagged GUI ok (30.5 s);
  **0 `.failure` files**.
- GPU-free benchmarks PASS (`baseline/bench-gpufree.txt`).
- **TabCycling, 5 × 20 iterations:** ns/op 2878195, 2174135, 2409865, 2242530, 2348365;
  B/op 1075449, 1075580, 1074852, 1080953, 1074868; allocs/op 5459, 5461, 5458, 5462, 5458.
  **Medians: 2348365 ns/op, 1075449 B/op, 5459 allocs/op.** The ns/op spread is about ±15%
  between runs, so allocs/op and B/op are the dependable signals; an ns/op difference is
  judged against that spread.
- testlayoutcheck PASS; `gofmt -l` lists nothing (the files an older memory called permanently
  unclean are clean at this HEAD); `wire diff` empty.
- Lint: golangci-lint v2.14.0 after a cache clean, **0 issues**, exit 0, no `level=error`.
- While planning, the owner committed `09bd0cb` (three lines appended to `owner_findings.md`).
  The baseline is taken on top of it.

## Phase 1: Characterisation safety net (no production change)
Status: Complete

- [x] Panel unit round trips against the current structs, in `test/unit/app/gui/panels/generalPanel/`,
  `layoutPanel/`, `bonusesPanel/` (D8). Measure coverage right after the first of them and
  record both numbers of the coverage rule.
- [x] Real-handler integration round trips (D8).
- [x] Harness: all-matches helper, `OpenPlayerZoneContent`, `OpenNeutralZoneContent`,
  `ZoneContentHandler`, the measured X point (D8).
- [x] The 36 window flows and the six Reset tests (D8). Whatever the unchanged code does is the
  pinned behaviour. If opening a dialog alone changes the rows or the unsaved flag (the
  regrouping quirk), pin the observed result and report it in the Phase Summary.
- [x] The two goldens: record with an exact `-run '^…$'` filter and `-args -update`, re-run
  without `-update`, then list files with `git status --short --untracked-files=all`: exactly
  two new goldens, no modified one.
- [x] Event-routing flows for the sections the matrix shows without one.
- [x] Fill in the section verification matrix.
- [x] `gofmt -l` on the new files; lint.
- [x] Save the working-tree inventory with content hashes, and a copy of the panel unit tests,
  to `.agent/memories/batch-n/phase1/` (D8, "Phase evidence").

### Verification Plan
- The inventory shows no change under `app/`, `internal/` or `cmd/`.
- Unit suite; coverage: comparable set not below Phase 0, total recorded as the **new floor**
  (N18); `./test/...`; tagged integration; tagged GUI (0 `.failure`, no existing golden
  modified); testlayoutcheck; lint 0.
- Run the new window flows twice to rule out flakiness.

### Phase Summary
Run 2026-12-20, HEAD `09bd0cb`. No file under `app/`, `internal/` or `cmd/` changed
(`phase1/git-status.txt`, `phase1/hashes.txt`; the panel unit tests are copied to
`phase1/panel-unit-tests/`).

**Coverage (N18).** Total **72.1317% (6199 / 8594)**: this is the new floor. The old `panels`
package enters the profile at 190 / 546, exactly the predicted reach. Comparable set
**74.6645% (6009 / 8048)**, up from 74.3787% (5986 / 8048), because the panel tests also execute
component and driver code.

**Gate.** Unit suite 194 packages ok; `go test ./test/...` 196 ok; tagged integration ok; tagged
GUI ok (29.4 s); 0 `.failure` files; exactly two new goldens, none modified; testlayoutcheck
PASS; `gofmt -l` empty; lint 0 (exit 0, no `level=error`); `wire diff` empty; `go vet` × 3
clean. The new window flows ran twice (84 passing subtests the second time).

**What was written.**

- Unit: `test/unit/app/gui/panels/{generalPanel,layoutPanel,bonusesPanel}/` with
  `common_test.go`, `new<Panel>_test.go`, `loadFromState_test.go`, `saveToState_test.go`.
  Method: put a section's values into the state, load the panel (constructor or
  `LoadFromState`), `Reset()` the state, `SaveToState()`, compare the **whole** state. That
  also catches a section writing into another section's field. Layout starts from "settled"
  defaults, because the default guard randomization (0.05) is not exactly representable by the
  float32 slider and the first save rounds it once (pre-existing).
- Integration, untagged: `test/integration/panelSections_integration_test.go`, 14 section cases
  through the production validator (reload, reset, next-frame save). A probe confirmed the
  validator keeps every requested value, so no case is vacuous.
- Harness: `AppRunner.ButtonRectangles` (all matches by label and X range, no Y limit);
  `LayoutAndZonesTabHandler.OpenPlayerZoneContent`, `OpenNeutralZoneContent(quality)`,
  `DragPlayerZoneSizeToMaximum`; `ZoneContentHandler` (`AddContent`, `RemoveRow`,
  `ResetToDefault`, `OpenRules`, `Close`); `ContentRulesHandler` (`AddOrUpdateRule`, `Apply`,
  `Cancel`); `GeneralTabHandler.DragFactionLawExperienceToMaximum`;
  `BonusesAndBansTabHandler.AddDefaultBonus`; coordinates in `handlerCoordinates.go`.
- Window flows, tag `integration_test`:
  `test/integration/zoneContentDialog_integration_test.go`. Eight flow kinds × six targets =
  **48 subtests** (N5's six flows, the Reset check, and a title check that proves routing),
  plus one test pinning the regrouping quirk. All start from one saved fixture holding a
  distinct row per neutral tier and for the Hub, on Geometric Hub in advanced mode.
- Event routing, tag `integration_test`:
  `test/integration/panelSectionEvents_integration_test.go` (4 tests).
- Goldens, tags `integration_test && gui`:
  `test/integration/gui/zoneContentDialogSnapshot_integration_test.go` (2 tests, 2 goldens).

**Measured harness facts.** Unscrolled, the four tier buttons sit at Y 553, 761, 969, 1177 and
the Hub's at 1301; the list offset reaches 386 px (506 with a hub) and bounds shift by exactly
the offset. The dialog X is at (panel right − 23, panel top + 28). Inside the content dialog the
list also reports clipped rows, so buttons are looked up inside the panel shrunk by its 14 px
inset. Manage Rules on the first Player mine ("Sawmill") offers "Distance to road / Next To" by
default, which that row lacks.

**Findings.**

- Opening and closing a dialog whose rows are already in section order changes nothing and
  leaves the document saved, for all six targets.
- The regrouping quirk is real and now pinned: rows stored as treasure-then-mine come back as
  mine-then-treasure on the first frame the dialog draws.
- Mutation check: with the Low setter, the Medium getter, the Lowest player flag and the High
  title deliberately broken in `layoutPanelZones.go`, 11 targeted subtests failed. The file was
  restored (no diff under `app/`).

**Deviations.**

- No separate "advanced mode zeroes the simple count" test: the validator does that
  regardless of the panel, so the test proved nothing about sections. The simple and the
  advanced counts have a case each instead.
- The tagged files are not seen by the lint gate on Windows. A tagged lint run was read for
  the new files only; the remaining `funcorder` notes in `handlerCoordinates.go` follow that
  file's existing layout.

**Owner activity during the phase.** `ed77b5d` (new game data under `data/`, 66 example
templates with a `descBlocks` field the schema does not know) made
`TestRmgTemplate_RoundTripAllExamples` fail. The owner reverted it locally (HEAD is `09bd0cb`
again, one commit behind origin) and filed a backlog item; that schema work follows Batch N.
`owner_findings.md` carries an uncommitted owner edit: preserve it.

**Section verification matrix.**

| Section | Unit round trip | Real-handler round trip | Event routing |
| --- | --- | --- | --- |
| General `templateSection` | template, experimental size, trimmed name, tournament count | template | player count drag, experimental toggle, map size pick (existing) |
| General `heroRestrictionsSection` | hero restrictions, max raised to min | hero restrictions | game mode (existing) |
| General `rulesSection` | experience rules | experience rules | **new** faction law slider |
| General `victoryConditionsSection` | conditions, tournament options, unknown victory × 2, Hold City, Tournament | conditions, tournament options | victory pick, condition rule (existing) |
| Layout `topologySection` | topology | topology | topology pick (existing) |
| Layout `connectivitySection` | connectivity | connectivity | roads toggle (existing) |
| Layout `zoneSizesSection` | zone sizes | zone sizes (hub topology) | **new** player zone size slider |
| Layout `difficultySection` | difficulty and density | difficulty and density | border guard drag (existing) |
| Layout `manualZoneEditSection` | event-only | event-only | zone editor open (existing) |
| Layout `zonesSection` | simple counts, advanced flag | simple counts | advanced toggle (existing), **new** Player content flows |
| Layout `neutralTierSection` × 4 | ascending and descending tiers | advanced tiers | **new** content flows per tier |
| Layout `hubTierSection` | hub castles | hub settings | **new** Hub content flows |
| Bonuses `startBonusesSection` | start bonuses | start bonuses | **new** add and remove a bonus |
| Bonuses `valueOverridesSection` | value overrides | bans and overrides | override, remove (existing) |
| Bonuses `banListSection` × 2 | banned items, banned spells | bans and overrides | ban item, ban spell, remove (existing) |

## Phase 2: Driver accessors (§2.7)
Status: Complete

- [x] `stateZoneContent.go` (D1) and its four mirrored unit test files (D8).
- [x] `LayoutPanel` (still in `panels`): replace the closure pairs and
  `openZoneContentDialog(get, set)` with the driver accessors and a private title lookup (D2).
  Titles, flags, click order and exclusivity unchanged.
- [x] Search the tree for the removed helper and for leftover getter/setter closures over
  content rows.
- [x] Save the working-tree inventory with content hashes to `.agent/memories/batch-n/phase2/`.

### Verification Plan
- Build; `go vet` × 3; unit suite; both coverage numbers not below Phase 1; every Phase 1 test
  green **unchanged**; tagged integration and GUI suites, 0 `.failure`, no golden moved;
  testlayoutcheck; lint 0; `wire diff` still empty.
- Compared with the Phase 1 inventory **by path and hash**, exactly six paths are new or
  changed: `app/gui/drivers/stateZoneContent.go`, `app/gui/panels/layoutPanelZones.go` and the
  four new unit test files.

### Phase Summary
Run 2026-12-20. The owner committed Phases 0–1 as `7aa20ff` ("First phases intermediate
commit") while this phase was in progress, so the working tree holds Phase 2 only and
`git status` isolates it. Artifacts in `.agent/memories/batch-n/phase2/`.

**Delivered.**

- [stateZoneContent.go](../../app/gui/drivers/stateZoneContent.go): `GetPlayerContentRows`,
  `SetPlayerContentRows`, `GetNeutralContentRows(quality)`, `SetNeutralContentRows(quality,
  rows)` and the private `getNeutralContentRows` mapping (Highest = Hub; `QualityUnknown` and
  the default branch return nil). Getters read the settings-only clone. The neutral setter
  returns before `UpdateState` when `neutral_zone.GetQualityFromIndex` does not recognise the
  quality, so an unknown selector neither changes nor flags anything.
- `layoutPanelZones.go`: the six closure pairs and `openZoneContentDialog(get, set)` are gone.
  The exclusive `switch` now calls `openPlayerContentDialog()` or
  `openNeutralContentDialog(quality)`; titles come from the private
  `getNeutralContentDialogTitle`. Titles, the player flag, click order and exclusivity are
  unchanged. Only the driver names the six row lists now (tree search).
- Unit tests in `test/unit/app/gui/drivers/stateZoneContent/`: the four mirrored files plus a
  `common_test.go` with the shared fixtures (30 tests and subtests).

**Gate.** Build; `go vet` × 3; unit suite 195 packages ok; `go test ./test/...` 197 ok; tagged
integration ok; tagged GUI ok; 0 `.failure`; no golden moved; every Phase 1 test green
unchanged; testlayoutcheck PASS; `gofmt -l` empty; lint 0; `wire diff` empty.

**Coverage.** Total **72.2480% (6222 / 8612)**, above the 72.1317% floor. Comparable
**74.7367% (6032 / 8071)**, above Phase 0 in statements and percentage. `panels` is 190 / 541
(five statements fewer: the closures).

**Mutation check.** With the setters' clone removed, Low mapped to the Medium list and an
unknown quality redirected to High, 21 unit tests and subtests failed. Restored.

**Deviation.** Seven paths instead of the six the plan listed: the shared test fixtures live
in `common_test.go`, as in the other mirrored test folders.

## Phase 3: `general_panel` (§2.9)
Status: Complete

- [x] Create `app/gui/panels/general_panel/` with the files of D4; move the code verbatim into
  its sections; move the test export.
- [x] Create `panels/types.go` with the `GeneralPanel` alias and `NewGeneralPanel` forwarder;
  delete `panels/generalPanel.go` and `panels/generalPanel_testexports.go`.
- [x] Move the unit tests to `test/unit/app/gui/panels/general_panel/generalPanel/` (D8,
  "Moving a panel's unit tests").
- [x] Save the working-tree inventory with content hashes to `.agent/memories/batch-n/phase3/`.

### Verification Plan
- Build; `go vet` × 3; unit; both coverage numbers; tagged integration and GUI (0 `.failure`,
  no golden moved); testlayoutcheck; `gofmt -l`; lint 0.
- `window.go` and `editorState_integration_test.go` are unmodified.
- Against the Phase 1 copy, the moved unit tests differ only in folder, import path and package
  qualifier, and they import `general_panel`, not `panels`.

### Phase Summary
Run 2026-12-20 on top of `7aa20ff`. Artifacts in `.agent/memories/batch-n/phase3/`; the gate
is scripted in `.agent/memories/batch-n/gate.ps1` (`-Phase <name>`), reused by later phases.

**Delivered.** `app/gui/panels/general_panel/` with `generalPanel.go`, `templateSection.go`,
`heroRestrictionsSection.go`, `rulesSection.go`, `victoryConditionsSection.go` and
`generalPanel_testexports.go`, exactly as D4. `panels/types.go` holds the `GeneralPanel` alias
and the `NewGeneralPanel` forwarder. `panels/generalPanel.go` and its test export are deleted.
The unit tests moved to `test/unit/app/gui/panels/general_panel/generalPanel/`.

**How the coordination is kept.**

- `SaveToState` calls template, hero restrictions and rules (which saves the conditions), then
  `templateSection.saveAllowedPlayerCount`, inside one `UpdateState`.
- The panel passes `rules.isPlayerCountLocked()` into the template widget builder when the
  split widget invokes the column builder, as before.
- `checkMoreMapSizes.Update(gtx)` stays inside the map-size row; the conditions widget still
  picks its children when built and runs `updateConditionOptions()` inside the returned widget.
- `getAllowedPlayerCount` became a package-private function (it never used its receiver).

**Gate.** Build; `go vet` × 3; unit 195 ok; `./test/...` 197 ok; tagged integration ok; tagged
GUI ok; 0 `.failure`; no golden modified or added; testlayoutcheck PASS; `gofmt -l` empty; lint
0 after a cache clean; `wire diff` empty. `window.go` and `editorState_integration_test.go`
are unmodified. Against the Phase 1 copy, the moved tests differ only in the import path and
the constructor qualifier, and they import `general_panel`.

**Coverage.** Total **72.2332% (6233 / 8629)**, above the 72.1317% floor. Comparable
**74.7119% (6030 / 8071)**. `general_panel` is 94 / 152; the old `panels` package is down to
109 / 406.

**Measurement noise.** The comparable set lost two covered statements against Phase 2, both in
`topologyConnectionService.go` (lines 362 and 391), which the random-topology unit tests reach
only on some runs. Nothing in Batch N touches that file. Read comparable differences of a
statement or two against that noise; the rule compares with Phase 0 (5986 / 8048).

**Lint lesson.** A comment directly above an alias is a doc comment and must start with the
alias name; the explanatory comment in `types.go` is therefore detached by a blank line.

## Phase 4: `layout_panel` (§2.9)
Status: Complete

- [x] Create `app/gui/panels/layout_panel/` with the files of D5; lift the Phase 2 lookup into
  `zoneContentOpener`; move the test export.
- [x] Add the `LayoutPanel` alias and forwarder; delete `layoutPanel.go`,
  `layoutPanelTopology.go`, `layoutPanelZones.go`, `layoutPanel_testexports.go` from `panels`.
- [x] Move the unit tests to `test/unit/app/gui/panels/layout_panel/layoutPanel/` (D8).
- [x] Save the working-tree inventory with content hashes to `.agent/memories/batch-n/phase4/`.

### Verification Plan
- As Phase 3, plus all 36 zone-content flows, the six Reset tests and
  [handlerScroll_integration_test.go](../../test/integration/handlerScroll_integration_test.go)
  green unchanged.

### Phase Summary
Run 2026-12-20. Artifacts in `.agent/memories/batch-n/phase4/`.

**Delivered.** `app/gui/panels/layout_panel/` with the eleven files of D5. `panels/types.go`
gained the `LayoutPanel` alias and the `NewLayoutPanel` forwarder (same four parameters).
`layoutPanel.go`, `layoutPanelTopology.go`, `layoutPanelZones.go` and
`layoutPanel_testexports.go` are deleted from `panels`. The unit tests moved to
`test/unit/app/gui/panels/layout_panel/layoutPanel/`.

**Decisions inside D5.**

- The content-rule handler and the zone-editor handler go straight to the structs that use
  them (`zoneContentOpener`, `manualZoneEditSection`); the panel no longer stores them. It
  still stores `previewHandler`, unread, as before.
- `zonesSection` owns the single `zoneContentOpener` and keeps the exclusive `switch`: Player
  button first, then `isContentClicked` of Lowest, Low, Medium, High and the Hub. A tier owns
  its button and its quality; the section that composes the tiers opens the dialog. That keeps
  the "first button wins, the rest are not polled" behaviour literally.
- `neutralTierSection.load(noCastle, withCastle, castlesPerZone)` and `getValues()` carry the
  three values; `zonesSection` maps the twelve state fields.
- The title lookup moved from Phase 2's private function on the old panel into
  `zoneContentOpener.go` unchanged.
- Every evaluation point of D5 is where it was: section widgets are built inside the column
  closures, conditional rows decide inside their own closures, both Hub conditions read
  `state.GetTopology()`.

**Gate.** Build; `go vet` × 3; unit 195 ok; `./test/...` 197 ok; tagged integration ok
(all 48 zone-content flows and the scroll tests unchanged); tagged GUI ok; 0 `.failure`; no
golden modified or added; testlayoutcheck PASS; `gofmt -l` empty; lint 0 after a cache clean;
`wire diff` empty. Against the Phase 1 copy the moved tests differ only in `common_test.go`:
the import path, the constructor qualifier and the named panel type.

**Coverage.** Total **72.2602% (6244 / 8641)**; comparable **74.7367% (6032 / 8071)**.
`layout_panel` is 92 / 161; the old `panels` package is down to 26 / 257.

## Phase 5: `bonuses_panel` (§2.9)
Status: Complete

- [x] Create `app/gui/panels/bonuses_panel/` with the files of D6.
- [x] Add the `BonusesPanel` alias and forwarder; delete `panels/bonusesPanel.go`. `panels`
  now holds only `types.go` and `previewPanel.go`.
- [x] Move the unit tests to `test/unit/app/gui/panels/bonuses_panel/bonusesPanel/` (D8).
- [x] Save the working-tree inventory with content hashes to `.agent/memories/batch-n/phase5/`.

### Verification Plan
- As Phase 3, plus the Bonuses persistence GUI tests green unchanged.
- No file under `app/gui/panels/*_panel/` imports `app/gui/panels`.
- No unit test imports `app/gui/panels` any more; total coverage is at or above the Phase 1 floor.

### Phase Summary
Run 2026-12-20. Artifacts in `.agent/memories/batch-n/phase5/`.

**Delivered.** `app/gui/panels/bonuses_panel/` with `bonusesPanel.go`,
`startBonusesSection.go`, `valueOverridesSection.go`, `banListSection.go`, `banListOptions.go`
and `entryRow.go`. `panels/types.go` gained the `BonusesPanel` alias and forwarder.
`panels/bonusesPanel.go` is deleted; `panels` now holds only `types.go` and `previewPanel.go`.
The unit tests moved to `test/unit/app/gui/panels/bonuses_panel/bonusesPanel/`.

**Decisions inside D6.**

- Each section has `handleAddClick` and `handleRemoveClick`; the panel calls the four adds
  (bonus, items, spells, overrides) and then the four removes in the same order, before it
  builds the frame's widgets.
- Each section resizes its own remove-button pool on load and after every change, and calls
  `onChanged`, which the panel binds to its `SaveToState`.
- `banListOptions` carries title, add label, empty label, `openPicker` and `describe`; the two
  option sets are built by `newBannedItemsOptions` and `newBannedSpellsOptions` in the same
  file, together with `banCategoryColor`.
- The panel no longer stores the GUI handler; only the start-bonuses section needs it.
- The row widget and the clickable-pool helpers became package functions in `entryRow.go`.

**Gate.** Build; `go vet` × 3; unit 195 ok; `./test/...` 197 ok; tagged integration ok; tagged
GUI ok (Bonuses persistence suite unchanged); 0 `.failure`; no golden modified or added;
testlayoutcheck PASS; `gofmt -l` empty; lint 0; `wire diff` empty. No subpackage imports
`app/gui/panels`, and no unit test does either.

**Coverage.** Total **72.9944% (6260 / 8576)**: the old `panels` package (Preview) left the
profile, as predicted. Comparable **74.7367% (6032 / 8071)**. `bonuses_panel` is 42 / 192.

## Phase 6: Final gate, review and close-out
Status: Complete

- [x] Full gate after `golangci-lint cache clean`: build, `go vet` × 3,
  `go test ./test/unit/... -count=1`, coverage (both numbers), `go test ./test/...`,
  `go test -tags=integration_test ./test/integration/...`,
  `go test -tags='integration_test,gui' ./test/integration/...` (0 `.failure`), GPU-free
  benchmarks, testlayoutcheck, `gofmt -l`, lint 0, `wire diff` empty. Use `-count=1` on the
  first run of a suite only.
- [x] TabCycling with the Phase 0 command; compare medians (N13); investigate and explain any
  allocs/op growth or more than 5% ns/op.
- [x] Independent implementation review on GPT-6.3 Astra (N17); apply or record every finding.
- [x] **Re-run the full gate after the review fixes.**
- [x] Documentation (D9).
- [x] Fill in Final Recap and Deployment Plan; refresh the handoff.

### Verification Plan
- Comparable coverage at or above Phase 0 in covered statements and percentage; total coverage
  at or above the Phase 1 floor; lint 0; 0 `.failure`; exactly two new goldens and no modified
  one; `git status --short --untracked-files=all` lists only Batch N files; nothing staged.

### Phase Summary
Run 2026-12-20. Artifacts in `.agent/memories/batch-n/phase6/` (benchmarks, allocation
profiles) and `phase6-final/` (the gate after the review fixes).

**Final gate (after the review fixes).** Build; `go vet` × 3; unit 195 packages ok;
`go test ./test/...` 197 ok; tagged integration ok; tagged GUI ok; **0 `.failure`**; no golden
modified; testlayoutcheck PASS; `gofmt -l` empty; **lint 0** after a cache clean (exit 0, no
`level=error`); `wire diff` empty; GPU-free benchmarks PASS.

**Coverage.** Total **72.9944% (6260 / 8576)**, above the Phase 1 floor of 72.1317%.
Comparable **74.7367% (6032 / 8071)**, above Phase 0's 74.3787% (5986 / 8048) in statements
and percentage.

**TabCycling (N13), median of 5 × 20 iterations, before → after.**

| | Before (Phase 0) | After |
| --- | --- | --- |
| ns/op | 2,348,365 | 2,134,615 |
| B/op | 1,075,449 | 1,077,818 |
| allocs/op | 5459 | 5485 |

- ns/op is inside the ±15% run-to-run spread. B/op is inside the spread too (the pre-move
  sources gave 1,080,277 on a second run).
- allocs/op is up by 26 in every run. Investigated by exporting the pre-move sources
  (`git archive 7aa20ff`, removed afterwards) and comparing allocation profiles:
  - every moved panel function allocates exactly what its predecessor did;
  - the extra objects are inside shared widget constructors (`NewLabeledRowWidget`,
    `NewDefaultWidgetSpacer`, the dropdown's label builder, `NewSectionWidget`);
  - 20 of the 26 disappear when `victoryConditionsSection.getWidget` is marked
    `//go:noinline` (5465 allocs/op): the compiler inlines that small method into its caller,
    duplicating its layout closure, and does not inline the widget constructors inside the
    duplicate, so their closures escape. Building the wrapper inline in the parent did not
    help;
  - the remaining 6 are the four Bonuses section widgets, now returned from section methods.
  The owner chose to leave the code as it is (N20).

**Implementation review.** See the plan review log: approved with three test-strength
findings, all applied, then the full gate re-run.

**Documentation.** README tree line; `test_observations.md` (panels entry rewritten);
review document (§2.7 and §2.9 marked fixed with progress notes, §9's N row, the progress
header, six link targets); `owner_findings.md` link target (N19); this plan's Inventory links;
the local memories (`ui-layout-panel`, `gui-and-tests`, `tooling-and-shell`); the handoff.

## Risks and open points

- **Click consumption.** A `Clickable` polled after its layout in the same frame reports
  nothing. Explicit button clicks are polled before the list is laid out, in today's order.
- **Layout-pass polls** (map-size checkbox, dropdown `WasUpdated`) must stay in the layout
  pass (D4).
- **Widget identity.** Sections are allocated once and never rebuilt per frame; only the
  widget closures are rebuilt, as today.
- **Lock evaluation time** for the player-count row (D4) must not move earlier or later.
- **Exclusive content-button switch** (D5): independent `if`s would change which clicks are
  polled in a frame.
- **Measured coordinates** (the header X, D8) are redone by measurement, never nudged.
- **The regrouping quirk** may make the "open and close with no edit" flow mutating for some
  row orders. Phase 1 pins what the unchanged code does.
- **Coverage** (N18): the total percentage drops once in Phase 1 by design. A drop in the
  comparable number is a real regression.
- **Toolchain.** Go is 1.27.5; the Phase 0 denominator may differ from Batch M's 8047 with no
  code change.

## Recorded for the owner, not assigned

- Opening the zone-content dialog regroups rows by dialog section and clamps counts, so merely
  opening it can reorder saved rows (pre-existing).
- `NewLayoutPanel`'s `previewHandler` is stored and never read (pre-existing; kept for API
  compatibility).
- The root module's `go mod tidy -diff` fails (pre-existing, carried over from Batch M).

## Final Recap
Batch N delivers review §2.7 and §2.9 with no behaviour change.

- **§2.7.** `drivers.State` owns the zone-content access: `GetPlayerContentRows`,
  `SetPlayerContentRows`, `GetNeutralContentRows(quality)`, `SetNeutralContentRows(quality,
  rows)`, with `neutral_zone.QualityHighest` addressing the Hub. The Layout panel no longer
  builds getter/setter closures.
- **§2.9.** The General, Layout and Bonuses panels live in `general_panel`, `layout_panel` and
  `bonuses_panel`, each a thin panel over private section structs (fifteen sections, one per
  file). `panels/types.go` keeps the public names and constructors; nothing outside the panels
  had to change.
- **Tests.** 30 driver accessor unit tests; headless unit round trips for all three panels;
  14 real-validator integration round trips; 48 zone-content window flows plus the regrouping
  pin; 11 event tests (seven of them "saved at once" checks for the Bonuses lists); two new
  goldens. No existing golden moved.
- **Numbers.** Lint 0. Total unit coverage 72.99% (6260 / 8576) after the one-time drop the
  owner accepted (N18); the comparable set rose from 74.38% to 74.74%. TabCycling: no time
  change, +26 allocations per operation (+0.5%), explained and accepted (N20).
- **Reviews.** Plan: two rounds (reject, then approve with changes), 18 findings applied.
  Implementation: approve with three test findings, applied.
- **Commits.** The owner committed Phases 0–1 as `7aa20ff` and Phases 2–6 as `4dbc7d7`; the
  batch was merged to `master` in #57 (`d188aa9`) on 2026-12-21.

Not done here, by owner decision: the game's new template data (`descBlocks`, alliances),
which needs a change to the read-only template schema. It followed Batch N in the same
session and was merged with it in #57.

## Deployment Plan
**Deployed:** steps 1 to 4 are done (owner commits `7aa20ff` and `4dbc7d7`, PR #57 merged to
`master` as `d188aa9` on 2026-12-21). Only step 5 remains: removing this plan, and Batch O.

1. **Owner review.** Read the working tree against the Phase 2–6 summaries. Worth a look:
   `app/gui/drivers/stateZoneContent.go`, `app/gui/panels/types.go`, one section of each panel
   (for the shape), and `test_observations.md`.
2. **Optional re-check.** `.agent/memories/batch-n/gate.ps1 -Phase recheck` runs the whole gate
   (build, vet × 3, unit with coverage, the three test suites, layout check, gofmt, lint after
   a cache clean, `wire diff`). It needs a GPU for the tagged GUI suite.
3. **Commit** the working tree (owner only). Git will show the three old panel files and their
   test folders as deleted and the new packages as added.
4. **Push and open the PR.** CI's coverage-decrease check will flag it: the total falls from
   74.4% to 73.0% because the panel packages are counted for the first time (N18). The 60%
   floor is not at risk.
5. **After merge.** Remove this plan (the owner's doc lifecycle), and pick up the template
   schema update for the new game data, then Batch O (§2.8, §2.10).
