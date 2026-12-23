# Wipes and the stack, judged (#3615 round 7, S75)

The round-7 judged set looks at two areas only: casting a mass wipe, and
whether to counter an opponent's spell. 40 all-heuristic four-seat games
with decision logs on develop `22ed7d590`, tables A and C (seeds
11000–11019 and 11100–11119, `--rotate --lockstep --block-grace 0`, no
stalls), decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. 146 windows were sampled: every
window offering a counterspell against an opponent's spell (63), every
own-main-phase window offering a wipe priced above −1 or where one was
cast (77), and six creature casts made the turn before the bot's own
wipe. Five blind passes judged them, never seeing the bot's pick.

| area | windows | judged | heuristic agrees |
|---|---:|---:|---|
| counter an opponent's spell | 63 | 45 | 30 (67%, 52–79) |
| cast a wipe | 77 | 41 | 29 (71%, 55–82) |
| creature before the bot's own wipe | 6 | 3 | 2 |

The 81 judged windows that turn on a wipe or a counter are strength-suite
positions (`judged-<game>-<seq>-s<seat>`, second tag `response`, `cast`
or `politics`); the 21 disagreements are in `known-misses.txt` against
#6657 (counters) and #6658 (wipes). Casting a creature before the bot's
own wipe was agreed with, so nothing is asked of it. One removal window
(Damn on the bot's own Consecrated Sphinx) is #6662, outside this area.

## A wipe kept for a board worth wiping (#6658)

`Config.KeepWipeReserve`, described in
[bot.md](../bot.md#a-wipe-kept-for-a-board-worth-wiping-6658-s75). It passes
4 of the 6 wipe disagreements it targets: `judged-95e4b010-476-s1`,
`judged-d33b07ff-591-s1`, `judged-0dcc07de-1350-s3` and
`judged-2d9fb3ec-906-s0`, and none of the 30 agreed wipe windows turns.
`judged-b1ff2c1d-1616-s3` (1v1, the opponent holding one card, so the
reserve is small) and `judged-d3615cc7-559-s3` (Avenger of Zendikar's
Plants are not yet big enough on the board to price) stay misses, with
`judged-41e22c68-1382-s2` (Day of Judgment with Syr Konrad out). Develop
`22ed7d590`, the three curated tables, seeds 1000–1031, two seatings,
lockstep, 2026-12-16 UTC:

| run | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---:|---|---|---|---|
| head to head against `heuristic-nowipereserve` | 192 | 99 / 93 | 51.6% (44.5–58.5) | +11 (−38 to +60) | 5 / 2 / 89 |
| develop against the pin | 192 | 110 / 82 | 57.3% (50.2–64.1) | +51 (+2 to +101) | 27 / 13 / 56 |
| this change against the pin | 192 | 108 / 84 | 56.2% (49.2–63.1) | +44 (−6 to +93) | 26 / 14 / 56 |

The games cannot tell it from noise (a cheap wipe held back rarely
decides a game); it is kept for the decisions it fixes. The strength
suite goes from 429 to 433 of 480 on develop `6b39c6f00`, the pin 305.

## A counter priced by what the spell would do (#6657)

`Config.PriceCounterThreat`, described in
[bot.md](../bot.md#a-counter-priced-by-what-the-spell-would-do-6657-s75).
It passes 11 of the 12 counter disagreements it targets (the counters on
Preordain, Faithless Looting, Arcane Signet, Night's Whisper, Raise the
Alarm, Big Score, Eureka Moment, Generous Plunderer, Pull from Tomorrow,
Utter End at a Ledger Shredder and Bite Down between two other seats) and
none of the 30 agreed counter windows turns. `judged-b1ff2c1d-1510-s3`
stays a miss: ScoreEval prices that Damnation near even, the opponents
losing a 3/1, a 4/2 and a token, and a commander lost to a wipe is not
charged its tax. The two Mana Drain-over-Counterspell windows stay too.
The frozen view of `judged-8cd2a400-2237-s3` gained the overloaded
Damn's `alternative_costs`, which the protocol now sends on the stack (an
additive change; positions are not snapshot fixtures).

Develop `22ed7d590`, the three curated tables, two seatings, lockstep,
192 games a run, 2026-12-16 UTC. The first version kept a counter at the
whole reserve whatever the opponents held; the kept one scales the
reserve by their mean hand over four:

| run | seeds | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---|---|---|---|
| first version vs `heuristic-nocounterthreat` | 1000–1031 | 93 / 99 | 48.4% (41.5–55.5) | −11 (−60 to +38) | 5 / 8 / 83 |
| first version vs `heuristic-nocounterthreat` | 2000–2031 | 93 / 99 | 48.4% (41.5–55.5) | −11 (−60 to +38) | 3 / 6 / 87 |
| **kept version** vs `heuristic-nocounterthreat` | 1000–1031 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 7 / 7 / 82 |
| **kept version** vs `heuristic-nocounterthreat` | 2000–2031 | 93 / 99 | 48.4% (41.5–55.5) | −11 (−60 to +38) | 4 / 7 / 85 |
| develop vs the pin | 1000–1031 | 110 / 82 | 57.3% (50.2–64.1) | +51 (+2 to +101) | 27 / 13 / 56 |
| **kept version** vs the pin | 1000–1031 | 110 / 82 | 57.3% (50.2–64.1) | +51 (+2 to +101) | 26 / 12 / 58 |

Over both head-to-head batches the kept version wins 189 of 384 (49.2%,
44.3–54.2), deals won both ways 11 and 14: no difference the games can
see, and against the pin it matches develop exactly. It is kept for the
eleven clearly wrong counters it removes. The strength suite goes from
433 to 444 of 480 on develop `c988e7176`, the pin 305.


**Mana Drain's refund and the commander (round 9).** Mana Drain declares
`counter_refunds_mana`, and the refund is priced at half of
`SpellPerMana` a mana of the countered spell, so `judged-c5f40132-1204-s3`
and `-1482-s3` pass. A sweep that takes the bot's commander charges its
tax and is never a kept counter's target; `judged-b1ff2c1d-1510-s3` still
misses, because Force of Negation pitching Counterspell prices 1.35,
under the 1.50 instant bar. On develop `800e46342` plus the change,
curated tables, both seatings, lockstep, rotation, 2026-12-17 UTC, no
stalls: against `heuristic-nocounterthreat` (the whole switch, #6675 and
this), seeds 1000–1031, 192 games, 97 / 95, 50.5% (43.5–57.5), Elo +4
(−45 to +53), deals won both ways 8 / 7; against the pin, seeds
1000–1015, 96 games, 60 / 36, 62.5% (52.5–71.5), Elo +89 (+17 to +160),
develop 59 / 37 on the same deals (one game of 96 went the other way).
