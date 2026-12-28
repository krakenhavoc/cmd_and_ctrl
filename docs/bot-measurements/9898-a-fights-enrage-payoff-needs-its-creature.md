# #9898: a fight's enrage payoff counts only when its creature fights

Found by the data146 arena round (round 11, A) on develop `86e0720c4`.

## What changed

`Config.FightPayoffNeedsFighter` (`config_answers.go`, on in `DefaultConfig`,
off in the baseline). `own_fight_row.go`'s `fightDamagePayoff` reads a damage
payoff row ("Whenever this creature is dealt damage", "Enrage: …", or one
naming its own card) as paying for a fight only when that row's creature is
the fighter or the victim. A row about any creature of the bot's ("whenever
a creature you control is dealt damage") still pays for every fight. It feeds
both the own-fight price (`ownFightRowValue`, #7274, #7406) and the
opposing-fight outcome (#8429).

Seed 14610400 T8 (`lcc-veloci-ramp-tor`, seat 3): Wayta, Trainer Prodigy's row
made Wayta (1/5) fight the bot's own Pantlaza, Sun-Favored (4/4) at the flat
+0.70, because Ranging Raptors' "Enrage: search for a basic land card" was on
the board. Neither fighter was the Raptors, so the fight set off nothing. On
the branch the same deal passes at T8.

## Games

`boteval strength --current heuristic --baseline
heuristic-without:FightPayoffNeedsFighter`, every deal in both seatings, lockstep,
seeds 14619000–14619011, on three tables that hold the Wayta deck:

| table | games | with the switch | 95% CI |
|---|---:|---:|---|
| veloci-ramp-tor, squirreled-away, animated-army, creative-energy | 24 | 12 | 31.4–68.6% |
| veloci-ramp-tor, grand-larceny, death-toll, deep-clue-sea | 24 | 12 | 31.4–68.6% |
| veloci-ramp-tor, revenant-recon, blood-rites, eldrazi-incursion | 24 | 12 | 31.4–68.6% |
| **all** | 72 | **36 (50.0%)** | 38.7–61.3%, Elo +0 (−80 to +80) |

All 36 deal pairs split: no deal was won in both seatings by the same side, so
the switch changed no game's winner here. The games can't show the value of
the fight it stops (three mana and Wayta's tap); the unit tests pin the
decision.

## Strength suite

2799 of 2988 positions, 0 new misses (189 known).

## Kept because

It removes a clearly wrong decision (a fight between two of the bot's own
creatures that sets off nothing) with no regression in games or the suite.
