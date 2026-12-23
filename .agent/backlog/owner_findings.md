# Personal findings and manual backlog

---

Last time I tried, Bonuses and Bans did not apply in the generated template in the game.
More testing is required.

---

Some of the custom connections are not being applied even though it is rendered in the manual
editor dialog and the preview panel - this was observed on the preview png.
Easiest way to reproduce this is to add an additional connection between 2 zones that already have
a connection - the arched outer connection will not appear in the png file.

---

Need to create some sort of OCR tool for agents and me to use when the need arises to debug
integration test goldens vs failure images.

---

New tournament specific topologies need to be added, and the tournament topology provider will
need to be reworked for them.

---

Need to check if hero hire ban is enabled when Single Hero, FinalBattle/Gladiator Arena or
Lost Start Hero options are activated. If it is not, need to fix it - this is a bug because in-game
this is the option that blocks players from recruiting additional heros.

---

Need to add Zone Content presets to be able to be applied, preferably on top of existing contents,
in the zone content editor dialogs for neutral zones. Maybe the same or a separate set of presets
should be added for player zones as well.

---

In rare instances there are preview artifacts. This is reproducible, likely because the artifacts
are caused because of calculation/position inaccuracies or something along those lines. There is an
[Editor state](../../output/research/Buggy$20Preview/Buggy%20preview.gen.json) for this scenario
already saved.

---

After adding Template model:

- [TemplateMapper](../../internal/mappers/templateMapper.go) - make a change to ToModel method -
  Variants need to be constructed in such a way
  that Zones inside it would have precalculated `Quality`, so probably the mapper needs the ZoneTierService
  (it's too big to be a simple helper).
- [Template Converters](../../internal/models/template_model/converters.go) - These functions must be
  completely removed - everything should use models, and for entities (in service to repository part)
  exclusively use mapper (but in theory this should not even be needed).
- [State](../../app/gui/drivers/state.go) - `templateRevision` should be completely moved to Template
  model.

---

## New Backlog items

Need to check this repo [Olden Era Maps](https://github.com/embrisa/OldenEraMaps/tree/main) to
import exact or similar template validation system with details listed for users to understand
in a separate (forth) `Validation` tab.

Additionally need to check [AuroraRMG](https://github.com/sany86russ/AuroraRMG/tree/main) for
validation, missing features and other technical additions.

---

Update the template entity with the newest game template data and expose the properties to be
editable in the template generator.

---

Fractal with 8 players and 1 neutral zone does not generate the same template every time. The
zones and connections are identical, but `Bridge-B-C` and `Bridge-G-H` swap places in the
connection list in about one generation out of eight (measured 2026-12-23: 76 of 600), so two
exports with the same settings can differ in the order of those two connections. Not seen with
2 to 7 players and 1 neutral, with 8 players and 0, 2 or 3 neutrals, or with 4 players and 6
neutrals (the shape the generator hash guard pins). The cause is not traced; the suspect is the
bridge between disconnected components in
[topologyConnectionService.go](../../internal/services/template_generator/providers/topology/base/topologyConnectionService.go).
Manual edit deltas match connections by name, so they should not be affected, but that was not
tested.

---
