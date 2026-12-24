# An activated fight at an opponent's creature reads its outcome (#7694, S75)

`Config.FightRowsReadOutcome` (`own_fight_row.go`; off =
`heuristic-without:FightRowsReadOutcome`). This came from bot41's politics and
targeting audit (#3615): 40 four-seat all-heuristic games on develop
`ff31426c5`, four precon tables, seeds 7890000–7890009, 7890100–7890109,
7890200–7890209 and 7890300–7890309.

An activated fight row declares nothing. Examples are Wayta, Trainer Prodigy's
"{2}{G}, {T}: Target creature you control fights another target creature",
Domri, Anarch of Bolas's −2, and Brash Taunter's "this creature fights another
target creature". So when the second pick was an opponent's creature, it was
priced as removed, whatever the two powers. `FightRowsHarmOwn` (#7274) prices
only a fight between two of the bot's own creatures, and `PriceFightBullets`
(#7456) only a modal spell's bullet. In seed 7890005, round 14, all nine of the
bot's possible fighters were priced +23.09 against a 16/14 Worldspine Wurm.
The bot sent Wakening Sun's Avatar 7/7 into it, and the Avatar died. In
7890004, round 5, Domri's −2 sent a 2/1 Thopter into a 3/3 at +5.05.

With the switch on, the two picks leave the ordinary target price, and the
fight is priced by `fightValue` (CR 701.14a). That is the kill when the
fighter's power kills the victim, less the fighter when the victim's power kills
it back. The old price stays in three cases: the bot has a payoff for its
creatures being dealt damage (an enrage row, Brash Taunter's own trigger); the
fighter dies and has a dies row (Dinosaur Egg's discover); or a death payoff is
on the board. The fight may be the point there. A pick with a declared entry
keeps its price too. No new card-text pattern is added (#7519): the row is read
with `own_fight_row.go`'s existing two.

`TestWaytaDoesNotFightACreatureItCannotKill` (the 7890005 r14 board) fails with
the switch off. `TestWaytaStillFightsACreatureItKills` and
`TestFightRowsReadOutcomeLeavesADiesFighter` are the guards.

Measured on develop `ff31426c5` plus this commit. Lockstep, rotation, `--block-grace 0`,
turn budget 60, `GOMAXPROCS=1` per game, decks from the `work/s82-cards` dump
with its 35 `reversible_card` printings flattened to the front face. Each
table has the two fight decks, lcc-veloci-ramp-tor (Wayta, Brash Taunter) and
blc-animated-army (Domri). Seating A seats on, off, on, off; seating B seats
off, on, off, on, on the same seeds. Wilson 95% intervals.

| table | seeds | games | switch on won |
|---|---|---:|---:|
| lcc-veloci-ramp-tor, blc-animated-army, dsc-death-toll, otc-most-wanted | 7891000–7891015 | 32 | 16 / 32 (33.6–66.4) |
| blc-animated-army, lcc-veloci-ramp-tor, m3c-creative-energy, mkc-blame-game | 7891100–7891115 | 32 | 18 / 32 (39.3–71.8) |
| lcc-veloci-ramp-tor, otc-desert-bloom, blc-animated-army, lcc-blood-rites | 7891200–7891215 | 32 | 16 / 32 (33.6–66.4) |
| **all, both seatings** | | 96 | **50 / 96, 52.1% (42.2–61.8); pairs 3 / 1 / 44 split** |

The fight rows in those games (an activated fight whose victim is an
opponent's creature, read off the decision logs, damage marked counted):

| | windows with one on offer | fights made | of them, killing nothing and losing the fighter |
|---|---:|---:|---:|
| switch on | 426 | 47 | 15, every one a kept case: Brash Taunter (indestructible, its own damage trigger), an enrage payoff on the board, or a dies-row fighter |
| switch off | 214 | 55 | 42 |

`boteval strength --seeds 8` (curated, against the pin `7f9090ce8b6f`,
`GOMAXPROCS=4`, `--parallel 4`) gave the same result with the switch on and
off: 32 of 48, 66.7% (52.5–78.3), Elo +120, pairs 11 / 3 / 10 split. The
curated tables hold no fight row. Strength suite: 2188 of 2639, the same on
and off, no new miss.

The games can't show a win-rate effect: fight rows come up a few times a game
at most, and the 96 games are within noise. The change is kept because it
removes a clearly wrong decision with no regression in games or the suite.
