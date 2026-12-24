# A planeswalker kept out of an attacker's reach (#7720, S75)

`Config.PriceExposedLoyalty` (`exposed_loyalty.go`), on in
`DefaultConfig()` and off in `BaselineConfig()`.

**`judged-4781eba2-1292-s1` and `judged-3c0bc43a-729-s1`: now pass.**
Grist, the Hunger Tide on 3 used its −2 on a small creature (+1.34)
over the +1 (+0.90), and Ugin, the Ineffable on 4 used its −3 on Erdwal
Illuminator (+3.84) over the +1 (+0.70). On both boards no opposing
creature could take the walker in one hit before the ability, and every
opponent had one after it. The −2 is now −2.68 and the −3 at Illuminator
−0.19; each walker takes its +1. Two #3615 positions of the same shape
pass too: Garruk's −3 down to 2 (`judged-5cde1f2c-950-s0`) and Ugin's −3
at Kessig Flamebreather (`judged-5acc2951-945-s0`).
`TestMinusAbilityKeepsTheWalkerOutOfReach` holds the four and fails with
the switch off. `exposed_loyalty_test.go` charges a −3 that leaves a
walker on 1 next to a 2/2, and leaves alone a −3 that kills the one
attacker, a walker with loyalty to spare, one already in reach and a
wall that cannot attack.

Card dump with its 35 `reversible_card` printings flattened, lockstep,
rotation, turn budget 60, `GOMAXPROCS=2`, Wilson 95% intervals. The head
to head is two chairs with the switch against two
`heuristic-without:PriceExposedLoyalty`, each deal in both seatings, on
two tables holding atraxa-superfriends.

| run | seeds | games | result |
|---|---|---:|---|
| atraxa-superfriends, dimir-ninjas, selesnya-tokens, golgari-reanimator; dimir-ninjas, atraxa-superfriends, mardu-vampires, group-hug | 7720000–7720011 | 48 | 21 / 48, 43.8% (30.7–57.7); pairs 0 / 3 / 21 split |
| the same tables | 7720100–7720111 | 48 | 28 / 48, 58.3% (44.3–71.2); pairs 4 / 0 / 20 split |
| both | | 96 | 49 / 96, 51.0% (41.2–60.8), Elo +7; pairs 4 / 3 / 41 split |
| `boteval strength --seeds 8` against the pin | 1000–1007 | 48 | 32 / 48, 66.7% (52.5–78.3), Elo +120; pairs 11 / 3 / 10, the same as develop `49d9f4dbb` |

Strength suite: 2258 of 2692, four known misses fewer than develop
`49d9f4dbb` (2254), no new miss; the pin passes 805.

What the games can't show: 96 games detect only a large change, so this
is no evidence of a gain, and a small loss is not ruled out. 41 of 48
deals split between the seatings. How often the charge fired was not
counted. The change is kept for the four positions above.
