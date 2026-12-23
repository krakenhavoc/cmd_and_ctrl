# Blocks, judged blind (blocks2): the cheaper creature spent (#7140, S75)

**Windows.** Two of #7140's three windows from blocks1's blind audit:
t05w03 (seed 141503, round 8, seat 0), Kessig Flamebreather chumping
Adeline so Veyran later trades with a Human, and t09w03 (seed 141907,
round 15, seat 0), Trostani as a deathtouch Wurm's partner on The Lord
of Pain. As for #7142, the frozen views could not be re-captured, so
each is a hand-built `judged` / `block` position cut down to the
review's facts: `blocks2-spend-adeline-s0` and
`blocks2-spend-menace-pair-s0`. Both fail on `feat/bot-r11-blocks2-1`
and pass with the change, and `TestBlocks7140Positions` holds them to
the switch. The suite goes from 1022 to 1024 of 1151, with no other
position changed; the pin passes 479. The third window, t04w12 (Siren
Stormtamer and Yuriko on Professional Face-Breaker at 6), is not
reproduced on a cut-down board: there the bot's first block is a double
block on Scrawling Crawler instead, so it needs the real view.

`judged-8b0e9057-535-s1` (#6701) now also passes with
`BlockKillSaves` off, since the double block on Teysa is charged the
Master of Etherium her damage would kill. `TestBlockKillTheAttackerCanSaveIsNoKill`
turns `BlockSpendsCheapest` off too, so it still isolates its own switch.

**The change.** `Config.BlockSpendsCheapest` (`block_spend.go`); the
rules are in
[bot.md](../bot.md#a-block-spends-the-cheaper-creature-7140-blocks2-s75).
`block_spend_test.go` fails with the switch off.

**Games.** As for #7142 above. The head-to-head tables are curated and
wide decks that chump and gang often: selesnya-tokens, mardu-vampires,
izzet-spellslinger, golgari-reanimator; and otc-most-wanted,
dimir-ninjas, jund-landfall, orzhov-aristocrats.

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-blockspendsany` | the two above | 161000–161015 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 1 / 1, 30 split |
| `boteval strength --seeds 8` against the pin, with the change | curated | 160200–160207 | 48 | 29 / 19, 60.4% (46.3–73.0), Elo +73 | 7 / 2, 15 split |
| the same, `feat/bot-r11-blocks2-1` | curated | 160200–160207 | 48 | 28 / 20, 58.3% (44.3–71.2), Elo +58 | 7 / 3, 14 split |

Against the pin, 47 of 48 games have the same winner on both builds,
and the flip (seed 160201) went to the change. The games cannot tell it
from noise. It is kept because it removes two clearly wrong declarations,
with no regression in the games or the suite.
