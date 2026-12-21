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

Need to block the ability to change player count when Tournament mode is selected. It should always
use 2 players only. Most of the current tournament topology variants will need to be removed, new
tournament specific topologies will need to be added and the tournament topology provider will
need to be reworked.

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

Check all of the places where `data.Vec2` is used and update the code to use Vec2 methods instead
of making calculations manually, like `positionAngle` and `FindOpenPosition`.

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
