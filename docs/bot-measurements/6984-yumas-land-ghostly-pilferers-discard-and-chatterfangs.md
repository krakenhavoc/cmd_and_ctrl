# Yuma's land, Ghostly Pilferer's discard and Chatterfang's Squirrels (#6984, #6809, #6665, S75)

`Config.SacrificeSurplusLands`, `Config.PriceSelfEvasion` and
`Config.PricePlusMinusX` (bot.md, beside the sacrifice payoffs and
Tinybones). Three rows the heuristic never used in #3615's judged13 and
round-11 scans: Yuma, Proud Protector's "you may sacrifice a land. If you
do, draw a card" (0 of 49 prompts), Ghostly Pilferer's "Discard a card:
This creature can't be blocked this turn" (0 of 641 windows) and
Chatterfang, Squirrel General's "{B}, Sacrifice X Squirrels: Target
creature gets +X/-X" (0 of 1,086 offers). `sacrifice_payoff_test.go`
pins Yuma both ways (a basic for a card at eight lands and an empty hand;
the land kept at three lands with a five-drop in hand),
`self_evasion_test.go` Pilferer (unblockable for the kill at 2 life
behind a 3/3; the card kept with no blocker to slip, and a spell kept at
40 life), and `plus_minus_x_test.go` Chatterfang (two Squirrel tokens for
an opponent's 3/2; a pass against a 6/6).

`sacrifice-payoff-a998c7fc-820-s0` is a Skyfisher Spider entry from a
logged game on develop `2414d1280` (blc-squirreled-away beside
otc-desert-bloom, lcc-veloci-ramp-tor and otc-grand-larceny, seed 70004):
the bot gives up a tapped 1/3 Trailtracker Scout, not its commander, to
destroy an opponent's 7/7 Gonti. Develop already passes it (#6984's
`PriceSacrificePayoffs`); it guards the answer. `judged-0b77ff66-863-s1`
(copy Pantlaza's discover X with Strionic Resonator) stays a known miss
with its label marked wrong: Pantlaza's "Do this only once each turn"
limits the copy too, and the engine keeps one tally per source, so the
pass is right.

Measured on develop `2414d1280` plus the change, 2026-12-19 UTC, decks
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, turn budget 60:

| run | tables | seeds | games | result | deal pairs won both ways |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-noengines9` | blc-squirreled-away / otc-desert-bloom / otc-grand-larceny / dimir-ninjas, and mixed M2, M3, M5 | 71000–71011 | 96 | 51 / 45, 53.1% (43.2–62.8), Elo +22 (−47 to +91), no stalls | 4 current, 1 other, 43 split |
| against the pin, this change | mixed M1–M8 | 72000–72003 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89 (+2 to +176) | 10 current, 2 pinned, 20 split |
| against the pin, develop `2414d1280`, same deals | mixed M1–M8 | 72000–72003 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 (−9 to +164) | 9 current, 2 pinned, 21 split |
| strength suite | | | 1,033 positions | 892 on both (no new miss); the pin 454 | |

In 16 logged all-heuristic games on that blc / otc-desert-bloom /
lcc-veloci-ramp-tor / otc-grand-larceny table (seeds 70000–70015), Yuma
traded a land in 12 of the 13 seat-games it was offered (develop 0): 34
of 40 prompts, a basic 26 times, a dual or Command Tower 6, and Dunes of
the Dead twice (its own death makes a Zombie, which the sacrifice cost
already credits); Pilferer was made unblockable in 1 of 3
(develop 0); Chatterfang's row (1 seat-game, 19 windows) met no creature
its Squirrels could kill and stayed unused.

Against the pin, 5 of 64 games played differently (all on M2 and M3, the
Yuma and Pilferer tables) and one changed winner, to today's seat. The
games are inside noise; the change is kept for the clearly wrong prices
it removes, with no regression in games or the suite.
