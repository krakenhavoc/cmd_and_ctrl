# Two waiting key spells count the queue (#8459, S75)

`Config.CounterWaitCountsQueue` (`counter_wary_queue.go`, read in
`counter_wary.go`'s `counterWary`; the field is in `config_bodies.go` after
`ReadKnownCounters`; off in `BaselineConfig` and as
`heuristic-without:CounterWaitCountsQueue`). It extends ADR 0246's
counter-wary wait (#7978) and #8142's bait rule.

**What was wrong.** `counterWary` tests each key spell alone. It waits when
`(1 − r)·v` is below `counterWaitShare·v·(1 − r/2)`, its value a turn later. #8142
skips a cheaper key spell as bait when that test would hold it too. With two
key spells in hand that both wait, the bot cast neither, and the turn's mana went
unused. The test assumes next turn's mana is free for the spell, but next turn
pays for only one of them, so the other waits two turns. In data108's seed
10810302, round 6, heuristic2 held Zegana, Utopian Speaker (+5.37) and Mist Dancer
(+6.71) "for a later turn" with five lands open, at a 48% risk from one seat.
Zegana came down a turn later and Mist Dancer two turns later.

**What the bot does now.** The switch applies where `counterWary` would pass: a
waiting key spell with no other cast to make. If another key spell payable now
would wait too, and the bot's mana next turn (one more land) can't pay for the two
cheapest of them, the lowest-priced one is tested at its two-turn value. That
value is `counterWaitShare²·v` at a quarter of the risk. If casting now is worth
more, that spell is cast as the others' bait, and the decision's key spell waits
as before. If the other key spell wouldn't wait at all, it is cast instead of the
pass. Nothing changes when only one key spell is payable, or when next turn pays
for two.

**Tests.** `counter_wary_queue_test.go`: Zegana and Mist Dancer with five Forests
open against three Islands, six cards and one counter seen. With the switch off
both wait. With it on, Zegana is cast. With four Forests (Zegana alone payable)
and with nine Forests (next turn pays for both), both still wait.

Measured in
[`../bot-measurements/8459-two-waiting-key-spells-count-the-queue.md`](../bot-measurements/8459-two-waiting-key-spells-count-the-queue.md).
