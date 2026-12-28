# Counter spells go on its own creatures (#9675)

Switch: `Config.CastReadsBeneficialClause` (`helpful_cast_pick.go`). What it does is in
[docs/bot](../bot/9675-counter-spells-go-on-its-own-creatures.md).

Both runs seat today's heuristic against `without:CastReadsBeneficialClause`, with the
cards' declarations on both sides. They were played with a throwaway test on `develop` at
`8a659e1f4c` plus #9555, before the change was rebased.

## Drafted decks

Two players, 40 cards, 20 life. Bots drafted 22 sets, seeds 52000–52059. Only pairings
where at least one deck holds a card the rule covers were played, each twice with the
switch swapped between the decks. Nine sets had any: dmu, iko, neo, otj, snc, stx, tdm,
tla, war.

| | switch on | switch off |
|---|---|---|
| wins, 1,100 games | 561 (51.0%, ±3.0) | 539 |

## Commander tables

Two to five counter spells in each deck's colors replaced random nonland cards. Four
players, two seats with the switch and two without, each deal played twice with the seats
swapped, seeds 9675100–9675199, on two tables: selesnya-tokens, azorius-counters,
golgari-reanimator, mardu-vampires; and mono-blue-artifacts, esper-control, simic-ramp,
boros-voltron.

| | switch on | switch off |
|---|---|---|
| wins, 400 games | 211 (52.8%, ±4.9) | 189 |

Neither run shows a loss, and both are too close to call a gain.
