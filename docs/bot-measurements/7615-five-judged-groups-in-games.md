# Five groups of judged mistakes, in games (#7615–#7619, S75)

The switches for a card of the bot's own given up (#7615), a cast its holds put
off (#7616), a yes that costs it (#7617), a counter's creature (#7618) and a
clamp's (#7619), measured as one batch. See [bot.md](../bot.md); three have
their own suite page: [#7616](7616-casts-a-hold-put-off-for-nothing.md),
[#7618](7618-a-free-counter-where-it-does-the-most.md) and
[#7619](7619-where-a-clamp-goes.md).

Same deals before and after, each side against `heuristic-pinned`
(`7f9090ce8b6f`): `boteval strength --tables curated --seeds 8 --seed 7800000`,
lockstep, both seatings, turn budget 60, `work/s82-cards` dump, 2026-12-24 UTC.

| pair | side | revision | games | wins | share (95% CI) |
|---|---|---|---:|---:|---|
| first | before | `f4091ade5` | 48 | 27 | 56.2% (42.3–69.3) |
| first | the batch, merged onto it | `71b148d35` | 48 | 30 | 62.5% (48.4–74.8) |
| second | before | `25f343ed5` | 48 | 31 | 64.6% (50.4–76.6) |
| second | the batch, merged onto it | `19f19341d` | 48 | 30 | 62.5% (48.4–74.8) |

The second pair is the code that merged, after develop had gained eleven PRs. In the
first, nine games ended differently and three changed winner, all to the batch's
side. In the second, eight did and one changed winner, against it. The two pairs
share their deals, so they are not independent.

**What this shows.** No sign of a regression, and no sign of a gain: the first
pair's lead did not repeat. The switches were not measured one at a time, so one that
costs a little could hide behind another.

**The suite.** No new miss. #7615 is worth 7 positions on its own branch, #7616 4,
#7617 2, #7618 2 and #7619 5.

**Changed since.** Two switches played in the first pair were dropped before the
second, because develop had gained a rule for the same decision:
`LeaderSkipsSharedDraws` (#7617) for #7764's `PriceFixedSymmetricDraws`, and
`BodyBeforeFlash` (#7616) for #7733's `FlashHoldCastsTheRest`.
