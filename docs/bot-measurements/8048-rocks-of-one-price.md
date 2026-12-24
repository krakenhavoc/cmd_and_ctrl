# Rocks of one price, ordered by colour (#8048, S75)

`Config.RockTieColours` (`rock_tie_colours.go`, one line in the cast price in
`moves.go`; off = `heuristic-without:RockTieColours`).

**The miss.** ADR 0126 §2 prices every two-mana rock with an open deficit the
same, +0.80, so when two are on offer the first in move order is cast. In
bot82's audit (32 all-heuristic four-seat games on develop `bbb24f82a`, seeds
8200000 + 1000·t + g, rounds 1–4), 22 own-turn windows offered two or more
different rocks, and in 19 the best two tied. Two picks were wrong:

- seed 8202001, round 2, otc-quick-draw (Stella Lee) on Mountain and Island:
  Everflowing Chalice kicked once (`{C}`) over Talisman of Creativity
  (`{U}` or `{R}`), "ramp first on turn 2";
- seed 8201003, round 2, m3c-eldrazi-incursion on Shrine of the Forsaken Gods
  and Forest: the same Chalice over Talisman of Curiosity.

With the switch, a cast priced as a mana source adds 0.01 for each colour its
rows make that the hand or commander asks for, divided by one more than the
bot's own sources of that colour (`landColorFit`'s score, #2677). Five missing
colours are 0.05, so only the order among rocks changes.

**Those windows, played again** on the branch, with the same seeds, chairs and
rotation (turn budget 3): seed 8202001 casts Talisman of Creativity ("ramp first
on turn 2, before Cast Dire Fleet Daredevil (+0.81)"), and seed 8201003 casts
Talisman of Curiosity. The unit test `TestRockTieGoesToTheColoursTheHandNeeds`
holds both shapes and fails with the switch off.

**Head to head**, two seats each, both seatings (A,B,A,B and B,A,B,A on the
same seeds), no rotation, lockstep, `--block-grace 0`, turn budget 40,
`GOMAXPROCS=1`, `work/s82-cards` dump with its 35 `reversible_card` printings
flattened:

| table | seeds | games | switch on wins | Wilson 95% | deals won by one policy in both seatings |
|---|---|---:|---:|---|---|
| `m3c-eldrazi-incursion, otc-quick-draw, dsc-miracle-worker, m3c-creative-energy` | 8048000–011 | 24 | 12 (50.0%) | 31.4–68.6 | none (12 split) |
| `dsc-death-toll, m3c-eldrazi-incursion, wubrg-dragons, dimir-ninjas` | 8048100–109 | 20 | 11 (55.0%) | 34.2–74.2 | 1 on, 0 off (9 split) |
| **all** | | 44 | 23 (52.3%) | 37.9–66.2 | 1 on, 0 off (21 split) |

The rock casts barely move: on the first table, the policies' Cards tallies
differ by one Mind Stone and one Talisman of Creativity.

**Strength** (`boteval strength --seeds 4`, curated, against the pin):
the same as develop `bbb24f82a` game for game, 16 / 24 (66.7%, 46.7–82.0%),
Elo +120, pairs 6 (5/1) / 6. Suite 2566 / 2789 on both, with the same misses.

**Verdict.** It is noise in games, but it removes a clearly wrong pick (a
colourless rock over the same mana with the colour the hand needs) with no
regression, so it is kept.
