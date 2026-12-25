# Mimic Vat copies the card under it (#8194, bot117)

bot117 (#3615, round 11 A) audited late-game mana use. It played 24
all-heuristic four-seat precon games on develop `7a1829317` (roll-up 88),
seeds 11700100–107, 11700200–207 and 11700300–307, on three lineups with
mana sinks. **Mimic Vat was offered 188 times in 3 seat-games and activated
once.** In seed 11700205, round 14, End-Raze Forerunners (7/7) was under
it. The bot was heads-up against a seat at 9 life with twelve sources open.
It cast Patron of the Vein, then Common Crook (+1.95), then drew with Arch
of Orazca (+1.20). The Vat stayed at +0.50, and the attack was a "two-turn
race".

**The cause.** The Vat's row declares one creature token and nothing about
the card exiled with it, so the copy was the flat token price whatever was
imprinted.

**The change.** `Config.PriceExiledCopyTokens` (`exiled_copy_token.go`, one
call in `moves.go` beside #6665's `exiledCardTokenValue`; off is
`heuristic-without:PriceExiledCopyTokens`) prices a row whose effect makes "a
token that's a copy of" a card exiled with its source by the best creature
card exiled with it. A copy that gains haste and leaves at the next end step
is priced as an unearth: `hasteAttackValue` plus `entersValue`. A copy that
stays (Soul Foundry) is priced as the permanent (`resolvedValueFor`).

| measurement | result |
|---|---|
| unit tests (`exiled_copy_token_test.go`) | a 7/7 under the Vat with an open opponent: the Vat is taken, and it is priced above the flat price. A 1/1 into a 6/6 blocker: no more than the flat price. Soul Foundry's lasting copy: priced as the permanent |
| the logged window (seed 11700205, round 14, seat 0, after Patron of the Vein), replayed through `DecideTraced` | on: Mimic Vat (+2.10). Off: Cast Common Crook (+1.95), with the Vat at +0.50 |
| head to head, on in two chairs against off in two, both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`, flattened `work/s82-cards` dump. Tables `blc-peace-offering, lcc-explorers-of-the-deep, mkc-deep-clue-sea, lcc-blood-rites` (seeds 11711000–015) and `lcc-blood-rites, lcc-ahoy-mateys, lcc-explorers-of-the-deep, lcc-veloci-ramp-tor` (seeds 11712000–015) | on 33 / 64, 51.6% (Wilson 39.6–63.4). 31 of 32 deals split, and 1 went to on in both seatings. 0 stalls. Mimic Vat was taken 7 times by each side (516 offers on, 418 off) |
| `boteval strength --seeds 4` (curated tables) against the pin `7f9090ce8b6f` | identical to develop `7a1829317` game for game: 16 / 24 (66.7%, 46.7–82.0%), Elo +120, pairs 6 (current 5, pin 1) / 6 split, 0 stalls |
| strength suite | 2630 / 2848 on the branch and on develop, with the same misses |

Kept because it removes a clearly wrong decision with no regression in
games or the suite. The games barely change, because the Vat is in only
two of these precons, and a creature card under it with the mana open is
uncommon.
