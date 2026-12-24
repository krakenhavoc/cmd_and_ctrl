# Chumps for fliers the ground can't hold, and with spare tokens (#6791, S75)

`Config.BlockEvasiveSwing` (`block_evasive_swing.go`) and
`Config.BlockSpareToken` (`block_spare_token.go`), both in
[bot.md](../bot.md).

| window | why it said no | now |
|---|---|---|
| `judged-e623cdb3-1421-s2` (judged50) | eight Squirrels and a 10/10 were counted as stopping two big fliers, so the 4/4 flier stayed home at 34 life facing 23 | chumps Patron of the Vein, one of the two accepted blocks |
| `judged-591102c2-1494-s0` (judged49) | nine damage at 21 life was priced at about one point, less than a 1/2 Plant | the same shape chumps with a Plant; the position itself was never captured, so only the unit test shows it |

The first position was read from the judged50 branch with each switch on and
off. It reached develop later, in roll-up 61, and passes there.

**Over-chumping.** With either switch on or off, all 2637 positions of
develop `cdb6d87171`'s suite get the same move, the pass count is the same,
and no known miss is new.

**How often the token rule fires.** In 12 all-heuristic games on
selesnya-tokens, mardu-vampires, boros-voltron and dimir-ninjas (seeds
679400–679411, decision logs kept) it chose three blocks, all in front of
Shredder, Shadow Master, whose hit takes half the life left. The flier rule
chose none.

2026-12-24 UTC, develop `cdb6d87171` plus the change, lockstep, rotation,
turn budget 60, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. "Off" is
`heuristic-without:BlockEvasiveSwing+BlockSpareToken`.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against off, the curated tables | 679100–679107 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0 | 0 / 0, 24 split |
| head to head against off, selesnya-tokens, mardu-vampires, boros-voltron, dimir-ninjas | 679200–679207 | 16 | 8 / 16, 50.0% (28.0–72.0), Elo +0 | 0 / 0, 8 split |
| `boteval strength --seeds 8` against the pin | 679300–679307 | 48 | 33 / 48, 68.8% (54.7–80.1), Elo +137 | 10 / 1, 13 split |
| off against the pin, same deals | 679300–679307 | 48 | 33 / 48, 68.8% (54.7–80.1), Elo +137 | 10 / 1, 13 split |

Every head-to-head deal split, and the 48 pin games have the same winner on
the same turn with the switches on and off. The games show neither a gain
nor a loss: the windows are rare. The changes are kept for the wrong
decisions they remove.
