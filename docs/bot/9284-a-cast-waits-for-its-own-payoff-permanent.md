# A cast waits for its own payoff permanent (#9284, S75)

`Config.CastWaitsForOwnPayoffSpell` (`own_payoff_spell.go`), read in
`cast_own_stack.go`'s `castWaitsForOwnStack` beside #8035's
`CastWaitsForOwnManaSpell` and #8397's `CastWaitsForOwnRamp`. Off:
`heuristic-without:CastWaitsForOwnPayoffSpell`.

**What was wrong.** #6696's `CastWaitsForOwnStack` holds a cast while the
stack holds only the bot's own items and one of them adds mana or cards (an
ability that adds mana or draws, a land search, a rock or dork spell, a
Treasure or untapped-land item). A permanent spell that pays on the cast was
not read. In bot259's instant-speed audit the bot cast Lightning Bolt (seed
2590205, turn 11) and Abrade (seed 2590005, turn 11) in response to its own
Electrostatic Field, so the Field's 1 damage to each opponent never came. In
seed 2590107, turn 12, it cast Return of the Wildspeaker's non-Human +3/+3 in
response to its own Craterhoof Behemoth, which then entered without it.

**What it does now.** With only the bot's own items on the stack, a cast
also waits while one of them is a permanent spell whose card, once on the
battlefield:

- has a triggered cast payoff (`cast_payoff`: Electrostatic Field, Fiery
  Inscription, Arcane Bombardment) or a `you_cast` row (Beast Whisperer,
  Third Path Iconoclast) that the cast sets off. The match is the turn plan's
  own (`plan_cast_payoff.go`'s `paysOnCast`): the payoff's spell kind, its
  least mana value and its from-hand rule; or
- is a creature that the cast's team pump reaches (`mode_team_pump.go`'s
  `pumpReaches`: its subtype limits and least power), for a pump the card or
  its announced modes declare.

Priority comes back once each item resolves (CR 117.3b; the step doesn't end
until every player passes in succession with the stack empty, CR 500.2),
with the same casts on offer. An opponent's item on the stack still ends the
wait, as it always has. On replay, all three audit decisions pass and the
bot casts afterwards.

Tests: `heuristic/own_payoff_spell_test.go` (the Field case, a 4-or-more
payoff a 3-mana cast doesn't set off, the Craterhoof case, and a Human
creature spell the non-Human pump doesn't reach). Measurement:
[bot-measurements/9284-a-cast-waits-for-its-own-payoff-permanent.md](../bot-measurements/9284-a-cast-waits-for-its-own-payoff-permanent.md).
