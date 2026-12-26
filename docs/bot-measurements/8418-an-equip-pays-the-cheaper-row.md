# An equip pays the cheaper row (#8418, S75)

This measures `Config.EquipTakesCheaperRow` (`equip_cheaper_row.go`). With the switch
off, the seat is `heuristic-without:EquipTakesCheaperRow`. An equip is priced idle
while another offered equip of the same Equipment onto the same host costs less mana
([entry](../bot/8418-an-equip-pays-the-cheaper-row.md)).

## The issue's windows

Both are from data104's games on develop `0d46e8755`, under Puresteel Paladin's
granted Equip {0}:

| window | fixture | switch off (as logged) | switch on |
|---|---|---|---|
| seed 10410500, round 14, `boros-voltron` | `heuristic/testdata/data104-kaldra-equip-seven.json.gz` | Kaldra Compleat: Equip {7} → Aurelia | Kaldra Compleat: Equip {0} → Aurelia |
| seed 10410303, round 5, `mkc-deep-clue-sea` | `heuristic/testdata/data104-skullclamp-equip-one.json.gz` | Skullclamp: Equip {1} → Ainok Survivalist | Skullclamp: Equip {0} → Ainok Survivalist |

With the granted rows taken out of either window, the card's own equip keeps its
price (`TestEquipKeepsItsOnlyRow`).

## Replay

data104's Casual table `boros-voltron, selesnya-tokens, group-hug, azorius-counters`,
seeds 10410500–503. Settings were lockstep, rotation, `--block-grace 0`, turn budget
40, `--oracle-text`, `GOMAXPROCS=1`, on develop `649ab296b` and on the branch. The same
seat won all four games on both. 10410500, the Puresteel game, ended a round sooner on
the branch (round 15, not 16). The other three were the same game.

## Head to head

The same table, with two seats on and two off. Settings were `--rotate --lockstep
--block-grace 0 --turn-budget 40 --oracle-text` and `GOMAXPROCS=1`, on develop
`649ab296b`. Each deal was played twice, with the policies swapped
(`heuristic,heuristic-without:EquipTakesCheaperRow,…` and the reverse).

| seeds | games | on side wins | Wilson 95% | same side won both seatings | split | stalls, draws |
|---|---:|---:|---|---|---:|---|
| 10418100–115 | 32 | 15 (46.9%) | 30.9–63.6% | on 0, off 1 | 15 | 0, 0 |

In 15 of the 16 deals the same deck won on the same turn in both seatings. The other,
10418109, was replayed with decision logs, first with the arrangement as it was and
then with every seat off. The two games part at the switch's own decision, in round 7:
`boros-voltron` paid Sword of Fire and Ice's equip onto Aurelia with Equip {0}, not
{2}. After that the game took another course. The extra {2} doesn't show up as a
mistake anywhere. It's noise, from a different game.

## Strength

`boteval strength --seeds 4` against the pin `7f9090ce8b6f`. Develop `649ab296b` and
the branch were **identical game by game** (24 of 24): 15 / 24, 62.5% (42.7–78.8%),
Elo +89. In 5 pairs the same side won both seatings (4 current, 1 pinned), and 7 were
split. The suite was 2698 / 2904 on both, with 0 new misses. No suite table seats a
Puresteel Paladin, so the switch never fires there.

## What the games can't show

The window needs Puresteel Paladin with metalcraft and an unattached Equipment, which
happens in a few games of `boros-voltron` and `mkc-deep-clue-sea`. The switch is kept
because it removes a clear mistake, mana paid for nothing, and changes nothing else
that was measured.
