# A counter's sacrificed creature is a sacrifice (#7976, S75)

`Config.AltCostSacrificeLoss` (`alt_cost_sacrifice.go`; off =
`heuristic-without:AltCostSacrificeLoss`) changes how an alternative cost
that sacrifices one of the bot's permanents is priced (Flare of Denial's
nontoken blue creature, Dread Return's flashback):

- each such permanent is charged `sacrificeLoss`, less the chance it dies
  anyway;
- a counter credits no save of a permanent its own cost sacrifices;
- `keepsCounter` counts each nontoken permanent sacrificed as a second card.

| measurement | result |
|---|---|
| strength suite | 2503 / 2766 on the branch (on develop `c5efa0d51`), 0 new misses, pin 832 |
| head to head, switch on vs off, two seats each, rotated, each deal played in both seatings, turn budget 40, lockstep, `--block-grace 0` | 20 / 40, 50.0% (35.2–64.8), pairs 0 same / 20 split, 0 stalls |
| — table A: `azorius-counters, golgari-reanimator, dimir-ninjas, mono-black-aristocrats`, seeds 7410100–109 | 10 / 20, 10 split |
| — table B: `azorius-counters, esper-control, simic-ramp, mono-green-stompy`, seeds 7410200–209 | 10 / 20, 10 split |
| `boteval strength --seeds 4` vs the pin (curated) | 16 / 24 (66.7%, 46.7–82.0), Elo +120; pairs 5 current / 1 pinned same, 6 split; suite 2503 / 2766, exit 0 |

No game result changed, so no difference is detectable in games. The case
for the switch is the two logged windows, each now a unit test in
`alt_cost_sacrifice_test.go`:

- `TestFlareKeepsOffSacrificingTheCreatureItSaves`: bot74's 7400404 turn 4.
  Off, the bot sacrificed Faerie Mastermind to counter the Infernal Grasp
  aimed at that Mastermind (+0.60 over a pass). On, it passes.
- `TestFlareKeepsOffSacrificingTheCommander`: bot74's 7400203 turn 5. Off,
  the bot sacrificed its tapped commander, Dragonlord Ojutai, to counter an
  Imperiosaur. On, it keeps Ojutai.

`TestFlareSacrificesASpareCreatureForAThreat` checks that a spare 1/1 still
pays for Flare of Denial on a Wurmcoil Engine.
