# Wan Shi Tong, Librarian's half-X draw, declared (#8004, S75)

A catalog declaration with no new switch. Wan Shi Tong now declares
`DrawsIsX` with `HalvesX` beside `AnswerMakesBlocker`, as Hydroid Krasis
does, and `draw_value.go` prices the cast by the X it announces. The
existing `Config.PriceHalfXDraws` (#7138) gates that reading, so
`heuristic-without:PriceHalfXDraws` is the head to head's baseline. No deck
at the table holds Hydroid Krasis, the other card it reads.

**The miss.** The card declared only `AnswerMakesBlocker`, so every X was
the same +3.30, from X=1 to X=11 (bot77's seeds 7700401, 7700403 and
7700406, dimir-ninjas). The bot spent its mana elsewhere and cast it with
what was left: X=2 in an opponent's main phase on seed 7700406, with X=11
offered later in that game. In the unit test's ten-Island main phase, X=2 is
+3.42 and X=8 is +7.02 with the declaration; both are +2.22 without it.

**Head to head**, two seats each, both seatings (A,B,A,B and B,A,B,A on the
same seeds), no rotation, lockstep, `--block-grace 0`, turn budget 40,
`GOMAXPROCS=1`, on develop `0af10d778` plus this commit. Decks come from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| table | seeds | games | declaration read | Wilson 95% | deals won by one policy in both seatings |
|---|---|---:|---:|---|---|
| dimir-ninjas ×2, otc-desert-bloom ×2 | 8004000–015 | 32 | 17 (53.1%) | 36.4–69.1 | 1, declaration read |

Wan Shi Tong's X when it entered (its +1/+1 counters, read from the replays
of the same 32 games):

| | casts | X | mean X |
|---|---:|---|---:|
| declaration read | 9 | 0, 0, 3, 3, 3, 4, 6, 7, 12 | 4.22 |
| `without:PriceHalfXDraws` | 11 | 0, 0, 0, 1, 1, 3, 4, 4, 6, 9, 10 | 3.45 |

**Strength** (`boteval strength --seeds 4`, curated, against the pin):
identical to develop `0af10d778` game for game, 16 / 24 (66.7%, 46.7–82.0%),
Elo +120. Suite: 2547 / 2775 against develop's 2548, 0 new misses. The one
difference is `judged-5750cfee-752-s0` (Filigree Racer's crew, a known
miss). It passed in develop's run and missed in the branch's, and the other
bot77 branches show the same flip. Run alone, develop misses it too.

**What is left:** the X +1/+1 counters are a printed enters trigger, not an
entry replacement, so `EntryCounters` can't carry them, and the body is
still priced as a 1/1. A flash blocker at X=0 is still cast.

**What the games can't show:** one deck holds the card, and it is cast about
once a game. The change is kept because it removes a clearly wrong price
(X=1 and X=11 the same) with no regression.
