# Counter-wary bait holds every cast of a card it holds (#8720, S75)

`Config.BaitHoldsWholeCard` (`counter_wary_card.go`), on in `DefaultConfig`
and off in `BaselineConfig`. `counterWary`'s bait loop judged each cast move on
its own, and #8142's `BaitPassesWaitTest` skipped a bait that is a key spell
the wait test would hold. A modal spell offers a cast per mode and target, so
its high-priced variants were skipped as key spells while a low-priced variant
of the same card, priced under `counterKeyValue`, was cast as the bait: in
bot222's seed 222214, turn 6, Titania's Command at a 3-card graveyard (+3.96)
beside its own +6.48.

With the switch, a card any of whose casts the loop skips that way is skipped
in all its casts. #8459's queue (`counterQueueCast`) also counts each waiting
card once, as its best-priced cast, so the key spell it casts now is that
variant and not the cheapest-priced one. Off:
`heuristic-without:BaitHoldsWholeCard`.

`counter_wary_card_internal_test.go`: a seven-mana key spell held into three
open Islands, beside a four-mana modal spell with casts at +6.48, +5.52 and
+3.96. Off, the +3.96 cast is the bait. On, the queue casts the +6.48 variant
(without the queue change it would cast the +5.52 one); with a Grizzly Bears
in hand, the Bears is the bait.

## Games

| run | games | branch wins | share (95% CI) | pairs same / split |
|---|---:|---:|---|---|
| `boteval strength --tables 'm3c-graveyard-overdrive,dsc-death-toll,esper-control,simic-ramp' --baseline heuristic-without:BaitHoldsWholeCard`, seeds 1000–1013 (the run was stopped at 28 of 64 games; 2 deals drew in both seatings) | 28 | 12 of 24 decided | 50.0% | 0 / 12 |
| the same, `--tables 'azorius-counters,esper-control,simic-ramp,golgari-reanimator' --seeds 12` | 24 | 13 | 54.2% (35.1–72.1%), Elo +29 | 1 (1/0) / 11 |
| both | 52 | 25 of 48 decided | 52.1% (38.3–65.5%) | 1 (1/0) / 23 |
| `boteval strength --seeds 4` vs the pin `7f9090ce8b6f`, develop `405d940444` | 24 | 14 | 58.3% (38.8–75.5%), Elo +58 | 6 (4/2) / 6 |
| the same, branch (every game the same winner on the same turn) | 24 | 14 | 58.3% (38.8–75.5%), Elo +58 | 6 (4/2) / 6 |
| both again after rebasing on develop `ede40e876e` (roll-up 133, #8626, #8639): develop and branch | 24 each | 14 | 58.3% (38.8–75.5%), Elo +58, every game the same | 6 (4/2) / 6 |

Suite: 2762 / 2956 on both, the same misses, 0 new, on both develops. The games cannot separate
the switch from noise: a held modal key spell beside a bigger key spell, at a
counter risk over 40%, is rare. It is kept because it removes a clearly wrong
decision, the card the bot holds being cast in its weakest form, and changes
nothing else measured.
