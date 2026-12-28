# The team's next turn is the bot's (#9576, S75)

2026-12-28 UTC, develop plus #9556 (`37a4ec6394`). Switch: `Config.SharedTurnNext`
(`heuristic/shared_turn_next.go`; off = `heuristic-without:SharedTurnNext`). On in
`DefaultConfig`, off in `BaselineConfig`.

Under shared team turns the wire names one seat of a team, its primary one, as the
next to play. Five rules compared that seat with the bot alone. For the second
player of a team they now read the team's turn as the bot's:

| rule | what it did for the second player |
|---|---|
| `seatsBeforeUntap` (chump before the untap) | counted the teammate as an attacker |
| `ownNextSweep` (block before its own sweep) | never saw its own turn next |
| `tapIsFree` (free activations) | never saw a tap as free after combat, before the end step |
| `ownTurnNext` (an extra turn next) | kept blockers home before its team's extra turn |
| `forcedAttackAhead` (mana held for a forced attack) | valued forcing the teammate's attack |

Only the first has a game window. The other four were found by reading, and each has
a unit test that shows the difference with the switch off.

## The issue's window

`lcc-veloci-ramp-tor, mkc-blame-game, lcc-blood-rites, otc-most-wanted`, seed 9510000,
second game, turn 5, 22 life with 13 coming in, replayed from the decision log.

| switch | decision |
|---|---|
| off | Zulaport Cutthroat chumps the 5/5, as in the game |
| on | no blocks |

## Suite

`strength --no-games`: 2776 / 2965 on the base, with this switch, #9577's and #9575's
on, and with all three off. The reports are identical but for the contestant's name.
The suite's positions are free-for-all.

## Games

The three switches were played together, on against
`heuristic-without:SharedTurnNext+DrawPunishersCountTheStep+TeamLastChance`, as
`boteval arena --two-headed-giant --rotate --lockstep --block-grace 0 --turn-budget 40`.
Each lineup was played as a,a,b,b and as b,b,a,a on the same seeds.

| table | seeds | a,a,b,b | b,b,a,a | together |
|---|---|---|---|---|
| lcc-explorers-of-the-deep, lcc-ahoy-mateys, mkc-blame-game, lcc-veloci-ramp-tor | 9576000–9576011 | 7 / 12 | 5 / 12 | 12 / 24 |
| dsc-death-toll, blc-peace-offering, dsc-endless-punishment, m3c-graveyard-overdrive | 9577000–9577011 | 1 / 12 | 11 / 12 | 12 / 24 |
| both | | | | 24 / 48, 50.0% (95% CI 36.4%–63.6%) |

No game stalled. All 24 deals split: the same decks won whichever side had the
switches, so they decided no game. **The games show no gain and none is claimed.** The
rules fire rarely, the sample only checks for a large regression, and how often each
switch changed an answer was not counted. The card dump held only the cards of the
built-in decks, fetched from the Scryfall API.
