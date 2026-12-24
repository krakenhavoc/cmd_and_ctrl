# Tokens made X of (#8015, S75)

`Config.PriceXTokens` (`x_tokens.go`; off = `heuristic-without:PriceXTokens`).
It extends #6917's `Purpose.TokensCounted` with a count, `x`: the X the spell
was cast with (`game.TokenCountX`). `effects.CheckPurpose` allows it only on
the card itself. As with the other counts, `tokens` stays 0 and the row
declares each token's body. Four cards in the arena decks declare it:

| card | body | decks |
|---|---|---|
| March of the Canonized (enters) | 1/1 lifelink | lcc-blood-rites, lcc-veloci-ramp-tor |
| Secure the Wastes | 1/1 | mono-white-weenie, orzhov-aristocrats, selesnya-tokens |
| Grand Crescendo | 1/1 | selesnya-tokens |
| Entreat the Angels (either cost) | 4/4 flying | dsc-miracle-worker |

**The miss.** A printed `tokens` can't hold X, so these cards declared none.
March of the Canonized is an enchantment, priced by its declared purpose
alone, and it was +0.00 at every X: below passing, so it sat in hand. The
instants were priced by the mana they spend, so a 4/4 flying Angel was worth
no more than a 1/1 Warrior. With the switch on, the X the move names becomes
that many tokens of the body before the purpose is priced. A 10-land main
phase (unit board, `Rank`):

| card | X=1 | X=2 | X=3 | X=6 |
|---|---:|---:|---:|---:|
| March of the Canonized, off | 0.00 | 0.00 | 0.00 | 0.00 |
| March of the Canonized, on | 1.76 | 3.53 | 5.29 | 10.58 |
| Secure the Wastes, off | 0.10 | 0.60 | 1.20 | 3.00 |
| Secure the Wastes, on | 0.10 | 0.89 | 1.93 | 5.06 |
| Entreat the Angels, off | 1.80 | 3.00 | 4.20 | 7.80 |
| Entreat the Angels, on | 4.06 | 9.31 | 14.57 | 30.34 |

**Head to head**, two seats each, both seatings (A,B,A,B and B,A,B,A on
the same seeds), rotation, lockstep, `--block-grace 0`, turn budget 40,
`GOMAXPROCS=1`, on develop `a21c0e575` plus this commit. Decks come from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| table | seeds | games | switch on wins | Wilson 95% | deals won by one policy in both seatings |
|---|---|---:|---:|---|---|
| lcc-blood-rites, lcc-explorers-of-the-deep, lcc-ahoy-mateys, lcc-veloci-ramp-tor | 8015100–107 | 16 | 8 (50.0%) | 28.0–72.0 | none |
| selesnya-tokens, azorius-counters, golgari-reanimator, mardu-vampires | 8015200–207 | 16 | 8 (50.0%) | 28.0–72.0 | none |
| **both** | | **32** | **16 (50.0%)** | **33.6–66.4** | **none** |

No stalls. Every deal was won by the same chair in both seatings, so the
games can't tell the policies apart. What changed is when the cards are cast:

| card | switch | windows offered | taken | games used / offered |
|---|---|---:|---:|---|
| March of the Canonized | on | 7 | 4 | 4 / 4 |
| March of the Canonized | off | 30 | 3 | 3 / 4 |
| Grand Crescendo | on | 114 | 2 | 2 / 3 |
| Grand Crescendo | off | 87 | 1 | 1 / 3 |
| Secure the Wastes | on | 108 | 3 | 3 / 3 |
| Secure the Wastes | off | 241 | 3 | 3 / 3 |

Without the switch, March of the Canonized was passed over in 27 of the 30
windows it was offered in. With it, it was cast in 4 of 7.

**Strength.** `boteval strength --seeds 4` against the pin: 16 / 24 (66.7%,
46.7–82.0), Elo +120, pairs 5 / 1 / 6, 0 stalls, the same on develop
`a21c0e575`: all 24 games had the same winner on the same turn. The
suite is 2553 / 2775 on both develop and the branch (pin 837), with 0 new misses.

**What the games can't show.** Entreat the Angels was not drawn in a
measured game: dsc-miracle-worker sits at none of these tables. The
Master of Keys is flat at every X too (+4.06), because its X counters come
from an enters trigger. That is #8004's gap, so this change leaves it.
