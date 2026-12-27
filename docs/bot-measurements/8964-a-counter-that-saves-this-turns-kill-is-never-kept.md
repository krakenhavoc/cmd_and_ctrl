# A counter that saves this turn's kill is never kept (#8964, S75)

`Config.CounterWarGuardsLethal` (`counter_war_lethal.go`), on by default, off in
the baseline and in `heuristic-without:CounterWarGuardsLethal`.

#8483's `CounterWarByStake` keeps a counter in a counter war when the bot's
spell it would save is worth less than the keep bar. A sorcery that isn't a
sweep and has no target has a stake of `SpellPerMana` per mana, so a team pump
that `lethalLine` cast as this turn's kill was priced as five mana.

Seed 2410004 (curated lineup `esper-control, izzet-spellslinger, simic-ramp,
mono-black-aristocrats`, game 5, `6bc6a7a3`), simic-ramp, turn 7:

- seq 1399: `Cast Overrun | lethal line: Overrun kills heuristic3 (24 to spare)`;
- seq 1402: esper-control casts Force of Negation at it;
- seq 1405: with Counterspell and 11 untapped lands, the bot passes: `hold for
  an opponent's turn: Cast Counterspell targeting Force of Negation (+3.00)`.

With the switch on, `lethalLine`'s cast is remembered for the turn (seat and
turn, as `HoldUpKeepsTurn` remembers a hold), and `keepsCounter` doesn't keep a
counter at a war spell that targets it. Both windows are test inputs taken from
the game (`testdata/bot241-overrun-*.json.gz`). `TestCounterWarGuardsTheLethalCast`
replays them on one policy: the bot now casts Counterspell at the Force, and
with the switch off it passes, as the game did.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against `heuristic-without:CounterWarGuardsLethal` | curated (three tables) | 241200–241211 | 72 | 36 / 36, 50.0% (38.7–61.3%); every pair split |
| head to head against `heuristic-without:CounterWarGuardsLethal` | precon, tables 1–5 and one deal of table 6 (the run was stopped at its time limit) | 241300–241303 | 42 | 18 / 18 and 6 draws (3 deals drawn in both seatings); every decided pair split |
| strength suite | | | 2958 positions | 2764, as on develop; no new miss |

Develop `f4e4bc1b9`, lockstep, rotation, turn budget 40, decks from the
`work/s82-cards` dump with its `reversible_card` printings flattened.

The games can't tell the change from noise. The window needs a lethal line that
an opponent counters while the bot holds a counter, and none came up in these
deals. It is kept because it removes a clearly wrong decision, and nothing
regressed.
