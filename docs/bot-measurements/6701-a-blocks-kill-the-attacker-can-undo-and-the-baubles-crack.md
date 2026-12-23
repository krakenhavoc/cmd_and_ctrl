# A block's kill the attacker can undo, and the Bauble's crack rate (#6701, #6666, S75)

`Config.BlockKillSaves` (`block_saves.go`). The last open window of #6701,
`judged-8b0e9057-535-s1`: Teysa Karlov (2/4, a commander) attacked beside
Selfless Spirit, and the bot double-blocked her with a Thopter and Master
of Etherium, scoring a commander kill (+1.68) over the Thopter's trade
with the Spirit (+1.55). Selfless Spirit's "Sacrifice this creature:
creatures you control gain indestructible" costs no mana and no tap, so
its controller keeps Teysa for the Spirit and the bot loses Master for a
Spirit. With the switch on, killing an attacker in a block is worth at
most what the attacking player's cheapest free save of it costs them: a
row declared `survive` with a Saves class covering the attacker and no
mana, life or tap of a tapped or creature source; the saver's own kill
value for a row that sacrifices it, nothing for a free one. A save with a
mana cost is left to `BlockTradeCosts`' trick risk. Two fixes #6913 tried
for this window broke the Aurelia and Boros Reckoner pairs; this one
passes all three and adds no new miss. The arena seats the switch off as
`heuristic-noblocksaves`.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `62c8ccc61` plus this change:

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-noblocksaves`, curated tables 2 and 3 (every Selfless Spirit deck) | 50000–50023 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 | none: 48 split |
| `boteval strength` against the pin, mixed tables M1–M8 | 52000–52003 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89 (+2 to +176) | 12 current, 4 pinned, 16 split |
| strength suite | | 1013 positions | 846 (+1, this window; no new miss), the pin 448 | |

An exact mirror head to head: the window did not come up on these deals.
It is kept for the clearly wrong decision it removes.

**Wayfarer's Bauble after #6846 (#6666).** 80 all-heuristic four-seat
games on the five mixed tables that hold a Bauble deck (M1, M4, M5, M7,
M8 of #3615's round 12, 16 games each, their base seeds, `--block-grace
0`, turn budget 60, same develop): the Bauble was cast in 24 seat-games,
its crack was offered in 22 of them, and it was cracked in **14 of 22,
64% (43–80)**: otc-most-wanted 2 of 3, dsc-endless-punishment 3 of 4,
dsc-death-toll 3 of 5, m3c-creative-energy 3 of 3, dsc-miracle-worker 3
of 7. Miracle Worker's 7 sat through 116 offered windows: its hand
rarely asks for a fifth or sixth land. No curated, wide, mixed or precon
deck holds Lotus Petal or Lion's Eye Diamond, so their use is not
measured in games; `TestOneShotCastIsNotChargedItsCard` pins the cast.
