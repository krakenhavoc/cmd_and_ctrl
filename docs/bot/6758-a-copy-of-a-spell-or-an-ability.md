# A copy of a spell or an ability (#6758, #6667, S75)

Rows that copy a spell or an ability on the stack were never used: Stella
Lee, Wild Card's "{T}: Copy target instant or sorcery spell you control"
in 0 of 26 seat-games (`otc-quick-draw`), Strionic Resonator's "{2}, {T}:
Copy target triggered ability you control" in 0 of 18. Nothing on the
wire said the row copied its pick, so the bot's own spell was priced as
countered (`cardTargetValue`, −2 × `CounterValue`, about −6.4) and an
ability on the stack at nothing. The rows now declare
`TargetPurpose.Copies` (`copies` on the wire, `effects.CopiesTarget`):
Stella Lee, Twincast, Reverberate, Strionic Resonator, Peter Parker's
Camera, Rootha, Kitsa, Overloaded Mage-Ring, Slick Imitator, Geistblast's
graveyard row, Errant, Uyo, Twinning Staff, Resonance Technician and
Drafna. With `Config.PriceCopies` (`copy_value.go`) a copied pick is
worth:

- a spell: what it is worth once it resolves (`resolvedValueFor`, the
  price a cast of it reads), at the X and modes it was cast with, never
  below zero. The copy is the row's controller's, so the same price
  whoever controls the original. The original's picks are not priced
  again;
- an ability: what its source row's declared purpose does
  (`purposeValue`), the row found by the stack item's label (an activated
  row's label, or a triggered row's with the source's name dropped from
  the front, as `ability_rows` spells it). A row that declares no purpose
  (Pantlaza's "discover X", `judged-0b77ff66-863-s1`) keeps the old
  price.

Such a copy is made while its pick is on the stack or not at all, so it
clears `LeftoverThreshold` rather than the instant-speed bar
(`copyUseOrLose`), as a turn's loyalty activation does. Off in
`BaselineConfig` and in the arena's `heuristic-nocopies`.

**A copy of a team-counter trigger (#6809).** Hakbal of the Surging
Soul's combat trigger ("each Merfolk creature you control explores")
declared nothing, so Strionic Resonator never copied it
(`judged-5316555a-1023-s1`). The row now declares `{fires: your_combat,
team_counters: 1, team_subtype: Merfolk}` (ADR 0241's amendment of
2026-12-21: a land revealed goes to hand instead, a card worth at least
the counter). With `Config.PriceCopiedTeamCounters`
(`copiedTeamCountersValue`) a copy of the bot's own triggered row that
declares team counters is worth one counter per creature of the subtype
it controls, times its counter doublers, at the weights Leyline of
Abundance's row is priced at; a copy that reaches no creature is worth
nothing. The 18 frozen strength views that hold Hakbal carry the
declaration, as a live view sends. `heuristic-noengines10` seats today's
heuristic with the switch off.
