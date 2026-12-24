# A block keeps a planeswalker at what it cost (#7913)

From bot68's audit of planeswalker play (round 11).

**What changed.** The board gives every planeswalker the same flat part,
`Permanent` (1.20), under its loyalty. A utility permanent has ADR 0126 §3's
mana-value floor, but a walker didn't. `walkerSaved` (block_walker.go)
prices the walker a block keeps at that board value. With
`Config.BlockKeepsWalkerAtCost` (`block_walker_cost.go`), the block's price
puts the floor under the walker's flat part: the larger of `Permanent` and
`PermanentPerMana` (0.50) per point of its mana value. Only the block reads
it.

**The audit.** 12 all-heuristic four-seat games on develop `5bcac2861`,
lockstep, rotated, `--block-grace 0 --turn-budget 40`, `GOMAXPROCS=1`,
decision log on. Table A was `atraxa-superfriends, blc-squirreled-away,
atraxa-superfriends, blc-family-matters` (seeds 6810000–6810005), and table B
`atraxa-superfriends, blc-peace-offering, blc-animated-army, selesnya-tokens`
(6820000–6820005). In seed 6820002, turn 6, Wildsear, Scouring Maw (6/6)
attacked Ugin, the Spirit Dragon on 6 loyalty (6.60). The animated Forest
that could block it cost 6.45 to lose, and the bot took no blocks. Ugin
died. Replayed with the switch, the Forest blocks (+0.55). Of the six other
lost-walker windows replayed, one more changes. In seed 6820000, turn 10, a
7/7 Fractal token now chumps a 14/14 Fractal to keep Garruk, Primal Hunter
on 5 (+0.81). Oko (3 mana) and The Aetherspark (4) are still lost to a block
that trades Atraxa elsewhere: the floor doesn't outweigh Atraxa.

**A first try, dropped.** Putting the floor into `permanentValue` itself,
for the board evaluation, attacks, removal and loyalty costs, changed six
strength-suite positions: four new misses
(`judged-02a5dffd-1664-s1`, `judged-0c9435fe-1916-s0`,
`judged-727d890c-1866-s1`, `judged-f2bf9f24-564-s2`) and two new passes.
The switch stays with the block.

**Head to head** against `heuristic-without:BlockKeepsWalkerAtCost`, the
same binary, both seatings (`on,off,on,off` and `off,on,off,on`), rotated,
lockstep, `--block-grace 0 --turn-budget 40`, `GOMAXPROCS=1`:

| table | seeds | games | switch on | share | 95% CI | deal pairs on / off / split |
|---|---|---:|---:|---:|---|---|
| A (above) | 6830000–6830011 | 24 | 12 | 50.0% | 31.4–68.6% | 0 / 0 / 12 |
| B (above) | 6840000–6840011 | 24 | 12 | 50.0% | 31.4–68.6% | 0 / 0 / 12 |
| **all** | | 48 | 24 | 50.0% | 36.4–63.6% | 0 / 0 / 24 |

In every deal the same chair won in both seatings. The change reached 6 of
the 24 deals (a different winning turn), but no deal's winner moved. It is
kept because it removes a clearly wrong block, not because it wins games.

**Against the pin** (`boteval strength --seeds 8`, curated): develop
`5bcac2861` and the branch are identical game for game, 25 / 48, 52.1%
(38.3–65.5%), Elo +14, pairs 6 / 5 / 13 split. All 48 games have the same
winner on the same turn. The suite is 2400 / 2751 on both (pin 821), with
0 new misses.

Decks come from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened.
