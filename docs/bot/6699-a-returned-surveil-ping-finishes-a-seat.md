# A returned surveil ping finishes a seat (#6699, S75)

In #3615's judged51 window `judged-56f79285-2100-s3` (seed 7830406, table
`lcc-blood-rites, mkc-revenant-recon, dsc-endless-punishment,
m3c-eldrazi-incursion`, round 12, the `mkc-revenant-recon` seat), the bot was at 1 life in its own end
step and heuristic1 was at 1 too. Mirko, Obsessive Theorist's end-step trigger
returned H.E.R.B.I.E., a 1/1 flier, instead of Whispering Snitch. Snitch's first
surveil each turn deals 1 damage to each opponent, and Tocasia's Dig Site
({3}, {T}: Surveil 1) would have set it off on the bot's next turn and killed
heuristic1. The return priced both cards as bodies. Snitch's row declared
nothing, and nothing on the wire said the bot could surveil.

**Declarations** (catalog, additive on the wire):

- Whispering Snitch's trigger declares one firing: `fires: you_surveil`,
  `damage_each_opponent: 1`, `life_gain: 1` (#7150's frequency). It fires at
  most once a turn, and the row says what one firing does.
- Tocasia's Dig Site's activated row declares `surveil: 1`. `Purpose.Surveil`
  was allowed only on a spell (#7150). The guard (`checkRiders`) now allows it
  on an activated row as well, never on a triggered one. `Priced` still ignores
  it.

**The price.** With `Config.ReturnSeesSurveilKill` on (`return_surveil_kill.go`;
off is `heuristic-without:ReturnSeesSurveilKill`; `BaselineConfig` leaves it
off), a creature card returned to the battlefield (`returnedPermanentValue`)
whose `you_surveil` rows deal or drain each opponent at least a live opponent's
life adds `returnSurveilKillShare × LethalBonus` for each such opponent. The
share is `tutorLethalShare`, 0.5, because the kill is a turn away. It counts
only when the bot has a surveil it can make by its next turn: a spell in hand
that declares one, or an activated row on another permanent it controls whose
mana cost its other sources pay. The source's own mana doesn't count when the
row taps it.

`TestReturnSeesSurveilKill` (heuristic) shows the effect on a small board.
The opponent at 2, no surveil source, and a Dig Site the bot can't pay for each
leave the pick to the bigger body. `TestReturnSeesSurveilKill6699` (suite)
runs the frozen window with the switch on and off. Its frozen view had the live
declarations stamped on additively: Snitch's row, Dig Site's surveil, and
Mirko's two rows (`you_surveil` counters, and the end-step return's
`reanimates`/`lesser_power` target). With them it passes and leaves
`known-misses/`.

The measurement is in
[../bot-measurements/6699-a-returned-surveil-ping-finishes-a-seat.md](../bot-measurements/6699-a-returned-surveil-ping-finishes-a-seat.md).
