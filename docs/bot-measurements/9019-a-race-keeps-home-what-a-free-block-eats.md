# A race keeps home what a free block eats (#9019, S75)

2026-12-27 UTC, on `752360c72` (develop with #9079) plus the branch. Switch:
`Config.RaceKeepsFreebiesHome` (`heuristic/race_freebie_home.go`, in
`config_attack.go`; off = `heuristic-without:RaceKeepsFreebiesHome`). On in
`DefaultConfig`, off in `BaselineConfig`. What it does:
[bot/9019](../bot/9019-a-race-keeps-home-what-a-free-block-eats.md).

Card data: a partial dump, not Scryfall's bulk file, whose host the machine could
not reach. It holds one printing of each card in the arena's and the picker's decks,
their tokens and the basics, so games may not replay move for move on a full dump.

| run | result |
|---|---|
| suite, before and after | 2766 / 2958 both, identical report |
| on against off, the issue's t4 table and its t3 table with `blc-animated-army` as a fourth deck, seeds 9019200–9019223, 96 games | 48 / 96; all 48 deals split |
| on against off, t3's three decks heads-up, seeds 9019300–9019347, 288 games | 144 / 288; all 144 deals split |
| on against off, precon tables, seeds 9019400–9019405, 72 games | 36 / 72; all 36 deals split |
| `strength`, curated, against the pin, `--seeds 24` | 91 / 144, 63.2% (95% CI 55.1%–70.6%), +94 Elo |

**No strength result.** In all 228 head-to-head deals both seatings ended on the same
turn with the same chair winning, so the switch decided none of them. That is a rare
rule, not a measured gain.

**Where it acts.** The issue's t3 table, three seats of today's heuristic, seeds from
2420300, with the switch on for every seat and then off. At least 33 games of each
finished, and the decision logs differ in two of them, with the same winner:

- seed 2420312, turn 9: with two Polygoyfs already declared at a seat on 5, the race
  added the commander Omo, Queen of Vesuva 1/5 for "4 now + 9 next turn". With the
  switch on Omo stays home. Both games end on turn 10.
- seed 2420324, turn 10: the race sent Owlin Spiralmancer 4/5 into Diluvian
  Primordial 5/5 for "13 now + 12 next turn" against 16 life. With the switch on it
  sends "11 now + 13 next turn". That game took one turn longer (12, not 11).

The issue's own two windows did not come up again: these games part from bot242's
before them. The t3 board, cut down, is `TestTheRaceKeepsTheWinderHome`. The t4
board, where a gang killed the Beastie, is not reproduced.

**Where it does not.** Dropping the fragility guard kept more home, but broke #7413's
judged board (Rendmaw and Bolg go with the Bird while the reserve is spare). In two
windows of the same games the guard sent a 1/1 for that reason.
