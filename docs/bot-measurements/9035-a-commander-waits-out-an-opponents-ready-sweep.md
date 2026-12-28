# #9035: a commander cast waits out an opponent's ready sweep

bot247, #3615 round 11, section A. Branch `feat/bot-r11-bot247-1` on develop `8c7b8652a`.

## What changed

`Config.CommanderWaitsOutStandingSweep` (`standing_sweep_commander.go`) is on in
`DefaultConfig` and off in `BaselineConfig`. A cast of the bot's own commander
from the command zone is charged for the worst opposing activated sweep that
would take it, when that sweep's controller can activate it before the bot's
next turn. That covers a walker with the loyalty for the minus, and any other row
whose mana value its controller's mana sources cover. A tapped Disk counts,
because it untaps before the bot's turn.

The charge is the commander's death at the sweep's share (`sweepRemoves`, which
reads the Disk's partial sweep at half). The death is the sick body as the cast
prices it, plus `CommanderBonus`, plus `CommanderTax` for this cast and each
earlier one, as `sacrifice_loss.go` prices a commander given up. The cast keeps
its enters triggers' value. A cast from hand is not read.

## Why

Seed 24700205, round 14: heuristic3 cast Gonti, Canny Acquisitor a third time
(+7.32) beside heuristic2's freshly cast Nevinyrral's Disk. The Disk fired the
next round (+20.63) and Gonti went home. Across bot247's 32 audit games (seeds
24700000 + 100·t + 0…7, four precon tables, lockstep, rotated, decision log
`all`), 3 of the 239 command-zone casts went into an opposing Disk, and all three
were recasts.

## Games

Head to head: two seats with the switch against two seats with
`heuristic-without:CommanderWaitsOutStandingSweep`. Each deal was played in both
seatings (`on,off,on,off` and `off,on,off,on`), lockstep, `--block-grace 0`,
turn budget 40, `--oracle-text`, the `work/s82-cards` dump. All three tables
hold at least two decks that run Nevinyrral's Disk.

| table | seeds | games | switch on won |
|---|---|---:|---:|
| blc-animated-army, dsc-jump-scare, m3c-tricky-terrain, mkc-revenant-recon | 90350000–011 | 24 | 12 |
| otc-quick-draw, mkc-deep-clue-sea, mkc-revenant-recon, otc-grand-larceny | 90350100–111 | 24 | 11 |
| dsc-jump-scare, otc-quick-draw, blc-animated-army, m3c-creative-energy | 90350200–211 | 24 | 13 |
| **all** | | **72** | **36 (50.0%, 38.7–61.3%)** |

Pairs (the same policy won both seatings): on 1, off 1, split 34. In 5 of the 36
deals the winning chair or the turn changed between the seatings. In the other
31, the same chair won on the same turn both times.

Replays of the 32 audit deals with the switch on: 2 of 32 played differently
(24700201 and 24700202). In 24700201 (unrotated, decision log `all`), round 7,
heuristic0 held Morska, Undersea Sleuth's second cast (+4.34 less 4.02) while
heuristic1's tapped Disk waited. It cast Tangletrove Kelp and Puresteel Paladin
instead. heuristic1 fired the Disk in its next upkeep (+18.39), and Morska came
down on round 9 at the same tax.

## Strength

`boteval strength --seeds 4` against the pin `7f9090ce8b6f`, run on develop
`8c7b8652a` and on this branch. Both played **the same 24 games**: 13 of 24,
54.2% (35.1–72.1%), Elo +29 (−107 to +165). The suite scored **2766 of 2958 on
both**, with 192 known misses and 0 new misses.

`go test` passes for `aiseat/...` and `docsguard`. `go vet` is clean, and
`golangci-lint --new-from-rev origin/develop` passes for the heuristic package.

## What the games can't show

A standing sweep is rare: 3 of 239 command-zone casts in the audit games, so 72
games can't tell a small edge from noise. The change is kept because it removes
a clearly wrong decision with no regression. The board the bot already has out
still dies to the Disk, and removal at the Disk is still priced at its body.
That's #9055.
