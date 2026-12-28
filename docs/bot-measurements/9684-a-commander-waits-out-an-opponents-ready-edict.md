# #9684: a commander cast waits out an opponent's ready edict row

bot277, #3615 round 11, section A. Branch `feat/bot-r11-bot277-1`, measured on develop `8a659e1f4` and rebased onto `bbb8a0a29`.

## What changed

`Config.CommanderWaitsOutReadyEdict` (`ready_edict_commander.go`) is on in
`DefaultConfig` and off in `BaselineConfig`. It charges a cast of the bot's
own commander from the command zone for an opposing activated row whose whole
effect is "Each opponent sacrifices a creature" and that targets nothing
(Professor Onyx's −3). The charge applies only when two things hold:

- The row's controller can activate it before the bot's next turn. A loyalty
  row counts if the walker's loyalty pays for it now. Any other row counts if
  its controller's other mana sources cover its mana value.
- The commander is what the bot would sacrifice. For a plain edict, that means
  nothing else is left after any upkeep edict: no creature of the bot's, no
  creature token from the cast, and no cheaper hand creature the leftover mana
  casts. For a greatest-power edict, it means nothing of the bot's is at least
  as big.

The charge is the commander's death, priced as `sacrifice_loss.go` prices a
commander given up: the sick body, plus `CommanderBonus`, plus `CommanderTax`
for this cast and each earlier one. What `upkeepEdictCost` already charged
the same cast is taken off. The cast keeps its enters triggers' value. A cast
from hand is not read.

## Why

In seed 27700203, round 13, heuristic1 cast Hazel of the Rootbloom from the
command zone for the third time ({4} of tax, +5.06), with no other creature.
The table was dsc-death-toll, m3c-eldrazi-incursion, blc-squirreled-away and
lcc-veloci-ramp-tor. Beside her was heuristic3's Professor Onyx at loyalty 6.
Onyx's −3 took Hazel on heuristic3's turn in the same round. `PriceUpkeepEdicts`
(#7617) reads only an edict that triggers in an upkeep: Sheoldred's, which held
Aurelia and Atraxa through two rounds in seed 27700307. Onyx's row declares no
purpose, and `edict_row.go` reads its label only for the bot's own Onyx.

The audit was 32 four-seat all-heuristic precon games, seeds 27700000 +
100·t + 0…7, lockstep, rotated, `--block-grace 0`, turn budget 40,
`--oracle-text`, decision log `all`. Tables:

- dsc-endless-punishment, otc-most-wanted, mkc-blame-game, lcc-blood-rites
- otc-desert-bloom, mkc-deadly-disguise, blc-peace-offering, m3c-graveyard-overdrive
- dsc-death-toll, m3c-eldrazi-incursion, blc-squirreled-away, lcc-veloci-ramp-tor
- atraxa-superfriends, mardu-vampires, golgari-reanimator, boros-voltron

31 games finished. Seed 27700205 hit #9603's stack overflow. They made 212
command-zone casts, 38 of them a third cast or later. This was the only one
that went in alone beside a ready opposing edict row.

## Games

The head to head put two seats with the switch against two with
`heuristic-without:CommanderWaitsOutReadyEdict`. Each deal was played in both
seatings (`on,off,on,off` and `off,on,off,on`), one game per deal, lockstep,
`--block-grace 0`, turn budget 40, `--oracle-text`, using the `work/s82-cards`
dump. Every table holds both Onyx decks. The measuring binary had trig124-3's
#9603 fix (`118637c91`) cherry-picked in. Without it, dsc-death-toll games
overflowed the stack (6 crashes in the first 25 games).

| table | seeds | games | switch on won |
|---|---|---:|---:|
| dsc-death-toll, dsc-endless-punishment, blc-squirreled-away, lcc-veloci-ramp-tor | 92770000–015 | 32 | 16 |
| dsc-endless-punishment, mkc-blame-game, dsc-death-toll, otc-most-wanted | 92770100–115 | 32 | 16 |
| dsc-death-toll, m3c-eldrazi-incursion, dsc-endless-punishment, golgari-reanimator | 92770200–215 | 32 | 17 |
| **all** | | **96** | **49 (51.0%, 41.2–60.8%)** |

The same policy won both seatings in 1 deal, for on (0 for off), and 47
split. There were 0 crashes and 0 draws. The switch fired in 4 of the 48 deals
(92770000, 001, 004 and 214). In 92770214 the "on" side won both seatings. In
its replay (seating A), round 9, heuristic2 held Valgavoth's third cast
(−4.70 after a 12.15 charge) beside heuristic0's ready Onyx, and cast Gray
Merchant of Asphodel for the kill instead.

## Strength

`boteval strength --seeds 4` against the pin `7f9090ce8b6f` was run on this
branch twice: once on, and once with `--current
heuristic-without:CommanderWaitsOutReadyEdict`. Both played **the same 24 games**:
14 of 24, 58.3% (38.8–75.5%), Elo +58 (−79 to +196). The suite scored **2787 of
2975 both ways**, with 188 known misses and 0 new misses.

`go test` passes for `aiseat/...`, `botarena`, `boteval` and `docsguard`. `go vet`
is clean, and `golangci-lint --new-from-rev origin/develop` reports 0 issues for
the heuristic package.

## What the games can't show

A ready opposing edict row is rare. Only the two Duskmourn decks carry one, and
the switch fired in 4 of 48 deals built around them. So 96 games can't tell a
small edge from noise. The change is kept because it removes a clearly wrong
decision, a lone commander cast into a walker that takes it the same round,
with no regression.

Opposing targeted removal on the battlefield isn't read: Grist's −2 and Ugin,
the Ineffable's −3. An opponent picks the target from the whole table, so the
commander isn't certain to be the one taken.
