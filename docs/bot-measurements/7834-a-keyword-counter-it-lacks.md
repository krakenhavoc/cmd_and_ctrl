# #7834: a keyword counter the creature lacks (judged58)

`Config.PriceKeywordCounters` (`keyword_counter_pick.go`, read from
`keywordOptionValue`). Off = `heuristic-without:PriceKeywordCounters`.
Develop `4cb74a090` (roll-up 65). Card data comes from the `work/s82-cards`
dump, with its 35 `reversible_card` printings flattened and its art-series
rows dropped.

## The window

judged58 played 32 all-heuristic four-seat precon games on develop
`4cb74a090` and scanned every "unrecognised choice" in their logs. In seed
8058404's round 11 (T4: `lcc-blood-rites, mkc-deep-clue-sea,
dsc-endless-punishment, m3c-creative-energy`), The Night of the Doctor's
chapter II returned Drana, Liberator of Malakir (flying, first strike) and
asked which counter goes on her: first strike, vigilance or lifelink. No
option was priced, so the first, a first strike counter, won. That counter
does nothing on Drana.

The options now say what they give. Each carries its keyword and the
creature it goes on (#7554's `grants` and `grants_to`), plus a new additive
`grants_stays` (on `game.ChoiceOption` and the wire's `PickOptionView`) that
marks the keyword as staying, a keyword counter (CR 122.1b), unlike
#7554's until-end-of-turn grants. The Night of the Doctor and Aragorn,
Company Leader set it. Me, the Immortal and Owen Grady, Raptor Trainer are
left as they were, because each offers a +1/+1 counter beside the keywords
and that option would need its own price. With the switch, an option is
worth what its keyword does for the creature now (`keywordGain`), and at
least `keywordCounterFloor` (0.25) on a creature of the bot's own that lacks
the keyword. A keyword the creature already has is worth nothing.

The strength-suite position `judged-157f4367-1645-s0` is the same window,
recaptured on this branch with the same seed and seating, so that its
options carry the new fields. Vigilance and lifelink are accepted, first
strike is the reject. With the switch the bot takes vigilance.

## Head to head

Two `heuristic` chairs (named `on`) against two
`heuristic-without:PriceKeywordCounters` chairs (`off`), 16 games per table
and seating, lockstep, rotation, `--block-grace 0`, `GOMAXPROCS=1`, turn
budget 60. Both tables hold lcc-blood-rites, the arena deck with The Night
of the Doctor. The second seating swaps the chairs on the same seeds.

| table (decks by chair) | seeds | seating A: on wins | seating B: on wins |
|---|---|---:|---:|
| lcc-blood-rites, mkc-deep-clue-sea, dsc-endless-punishment, m3c-creative-energy | 8058700–715 | 14 / 16 | 2 / 16 |
| lcc-blood-rites, otc-quick-draw, blc-family-matters, m3c-tricky-terrain | 8058800–815 | 11 / 16 | 5 / 16 |
| **both tables** | | 25 / 32, 78.1% (61.2–89.0) | 7 / 32, 21.9% (11.0–38.8) |

Both seatings: **32 / 64, 50.0% (Wilson 95% 38.1–61.9)**. Deal pairs: on
won both seatings 0, off won both 0, split 32. The chair, not the policy,
decides these deals. The window is rare (one in judged58's 32 games), so the
result is noise. The switch is kept because it removes a clearly wrong
answer, with no regression in games or in the suite. 0 stalls, 0 draws.

## Against the pin

`boteval strength --seeds 8 --parallel 1` (curated tables, `GOMAXPROCS=2`):

| | games | suite |
|---|---|---|
| develop `4cb74a090` | 31 / 48, 64.6% (50.4–76.6), Elo +104, pairs 15 same (11 / 4) / 9 split, 0 stalls | 2754 positions, judged 1979 / 2368 |
| this branch | identical: the same 48 games and winners | 2755 positions, judged 1980 / 2369 (the new position passes), 0 new misses |

Develop's binary refuses to load the new position (`unknown field "grants_stays"`, the suite decoder is strict), so its column is develop's own suite.

