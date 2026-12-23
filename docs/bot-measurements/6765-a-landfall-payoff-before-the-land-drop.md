# A landfall payoff before the land drop (#6765, S75)

`Config.LandfallPayoffFirst` (`landfall_first.go`);
`heuristic-landbeforepayoff` turns it off. Found by #3615's judged17
study: `judged-fcb9299d-1260-s3` played Blood Crypt (+8.03) before
Valakut Exploration (+1.50), so the land paid the payoff nothing that
turn. A land-drop decision is now replaced by the cast of a permanent
with a declared landfall row on offer above the bar, when the mana left
after it, with the land's and the board's landfall mana, still pays for
the biggest other card the turn could cast. The window itself stays a
known miss: Exploration first leaves six mana, and Lord Windgrace costs
seven with its tax, so the expert's line gives up the commander this
turn.

Decks from the `work/s82-cards` dump with its `reversible_card` printings
flattened, lockstep, rotation, `--block-grace 0`, turn budget 60, Wilson
95% intervals, no stalls, develop `ae5257a38` plus this change. The
head-to-head tables are wide `jund-landfall, atraxa-superfriends,
group-hug, dimir-ninjas`, curated A, and the m3c and lcc precon tables,
each deal played twice with the policies' seats swapped.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-landbeforepayoff`, the four tables | 114000–114011, 114100–114111, 114200–114211, 114300–114311 | 96 | 46 / 50, 47.9% (38.2–57.8) | 0 / 2, 46 split |
| the rule in those games | | | fired 12 times in 8 games (Avenger of Zendikar 4, Valakut Exploration 2, Tatyova, Lotus Cobra, Tireless Tracker, Tireless Provisioner, Sporemound, Omnath, Locus of Rage); the land was played later the same turn every time | |
| `boteval strength` against the pin, curated and wide tables, this change | 114500–114503 | 40 | 26 / 14, 65.0% (49.5–77.9), Elo +108 | 9 / 3, 8 mirror |
| the same deals, the switch off | 114500–114503 | 40 | 24 / 16, 60.0% (44.6–73.7), Elo +70; 38 of 40 games the same winner and turn, the other two (simic-ramp, 114500 and 114501 swapped) won by this change | 7 / 3, 10 mirror |
| strength suite | | 1132 positions | 991 both ways, no new miss | |

The games cannot tell the change from noise; it is kept for the clearly
wrong order it removes (`TestLandfallPayoffIsCastBeforeTheLand`,
`TestLandfallEnchantmentIsCastBeforeTheLand`).

**54001 A's own window (#7083).** `held-shield-294eda54-2063-s3` (`mana`
area, second tag `mana-sink`) is the turn-13 window itself, captured by
replaying precon blc seed 54001, first seating, on develop `4d39eb5f7`
(where data21 measured it; the game ends on turn 13 with the pin's win,
as measured). Riot Control is held up on exactly Sea of Clouds and two
Islands, and Wizard Class's `{2}{U}` level, a row with no stamped cost,
would tap them. It accepts the pass and rejects the level; the pin casts
Riot Control into an empty stack and misses it.
`TestWizardClassKeepsRiotControlsMana` (`suite/issue7083_held_shield_test.go`)
fails with `HoldUpChargesRows` off. Suite: 927 of 1041 against 926 of 1040
without the position, no new miss. It adds a position and changes no
behaviour, so its games are the ones above.

**Burn and drains on the stack (#7087, `Config.LifeSaveReadsStack`).**
`DrawSavesFromLethal`'s test also counts the damage and life loss that
opponents' stack items declare at the bot (`stack_life_save.go`).
`TestRevelationCastAgainstBurnOnTheStack` (4 life under a Lava Axe:
Revelation for 3 is cast in response) fails with the switch off;
`TestRevelationHeldWhenTheBurnDoesNotDecide` keeps it held at 10 life and
at 1. Develop `7e6c6e377` plus `feat/bot-r11-holds6-2` plus this change,
2026-12-21 UTC, mixed M1–M8, otherwise as above:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-nostacklifesave` | 121000–121003 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0, 32 split |
| `boteval strength` against the pin | 121100–121103 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89 | 11 current, 3 pinned, 18 split |
| `heuristic-nostacklifesave` against the pin, same deals | 121100–121103 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 | 11 / 4, 17 split |
| strength suite | | 1040 positions | 926, the same as without it, no new miss | |

63 of 64 games against the pin have the same winner (62 the same turn).
The one flip, M7 seed 121103 second seating, went to the change: lockstep
games differ only by the switch, and esper-control, which holds the
Revelation, won it on turn 20 where the pin had won on 16.
| head to head against `heuristic-noremovalpicks`, precon | 101000–101007 | 96 | 47 / 96, 49.0% (39.2–58.8), Elo −7 | 0 current, 1 baseline, 47 split |
| head to head against `heuristic-noremovalpicks`, mixed M1–M8 | 104000–104007 | 128 | 62 / 128, 48.4% (40.0–57.0), Elo −11 | 0 current, 2 baseline, 62 split |
| head to head against `heuristic-loyaltyaftercast`, mixed M1–M8 | 107000–107003 | 64 | 31 / 64, 48.4% (36.6–60.4), Elo −11 | 0 current, 1 baseline, 31 split |
| `boteval strength` against the pin, mixed M1–M8 | 106000–106003 | 64 | 34 / 64, 53.1% (41.1–64.8), Elo +22 | 8 current, 6 pinned, 18 split |
| the same, develop `ae5257a38` | 106000–106003 | 64 | 33 / 64, 51.6% (39.6–63.4), Elo +11 | 7 current, 6 pinned, 19 split |
| strength suite | | 1132 positions | 991, the same positions as develop, no new miss (pin 475) | |

Against the pin 6 of 64 games played differently and one changed winner,
to today's (M7 seed 106001, first seating). In the head to heads, both
mixed deals the baseline won twice are on M1. The first, 104000, diverges
at T5: esper-control casts Feed the Swarm at Sheoldred and plans Despark
at Purphoros, God of the Forge, where without the change it cast Sol
Ring; exiling the indestructible engine is the decision #7088 asks for,
and the game it loses later is the divergence. The games cannot tell;
the change is kept for the decisions it fixes.
