# Abdel Adrian exiles what a Soldier beats (#8402, S75)

`Config.PriceExileForSoldiers` (`abdel_exile.go`, in `config_general.go`; off in
`BaselineConfig` and as `heuristic-without:PriceExileForSoldiers`).

**What was wrong.** Abdel Adrian, Gorion's Ward's enters pick ("exile any
number of other nonland permanents you control until Abdel Adrian leaves the
battlefield. Create a 1/1 white Soldier creature token for each permanent
exiled this way") fell through to the flat "choose cards" 0.5, so the
enumerator's first answer, "choose nothing", stood in all 4 of bot152's prompts
(seeds 1521000 T5, 1521003 T7, 1521004 T7, 1521005 T6). The bot's own Inspiring
Leader and Oblivion Ring were offered at the same price as its creatures.

**What it does now.** The prompt is matched by its question, as Circus of the
Sun's is (#8336). Each pick is a trade:

- a creature is worth the 1/1 Soldier it becomes, less what it is worth on the
  battlefield (`permanentValue`). A card comes back when Abdel leaves (CR 610.3),
  so 15% of its worth is credited back; a token exiled ceases to exist
  (CR 111.7), so it is not;
- a noncreature permanent is never exiled: a Background's grant would go with
  it, an Oblivion Ring would hand back what it answered, and an artifact or
  enchantment does what a 1/1 doesn't.

So "nothing" still stands on a board whose creatures each beat a 1/1, and a
body a Soldier beats (a 0/1 Plant, a spent 1/1) is exiled.

**Left on #8402.** The Background grant seam: a Background's grant declares
nothing, so its cast and its removal are priced at the flat proxy. That needs a
new purpose and an ADR.
