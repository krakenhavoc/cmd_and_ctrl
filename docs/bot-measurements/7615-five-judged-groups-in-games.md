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

| side | revision | games | wins | share (95% CI) |
|---|---|---:|---:|---|
| before | `f4091ade5` | 48 | 27 | 56.2% (42.3–69.3) |
| the batch, merged onto it | `71b148d35` | 48 | 30 | 62.5% (48.4–74.8) |

Nine games ended differently. Three changed winner, all to the batch's side. An
earlier pair on the develop of the day before read 29 before and 30 after.

**What this shows.** No sign of a regression. Three games of 48 is inside the
noise, so it is not evidence of a stronger bot. The switches were not measured one
at a time, so one that costs a little could hide behind another.

**The suite.** No new miss. #7615 is worth 7 positions on its own branch, #7616 4,
#7617 2, #7618 2 and #7619 5.

**Changed since.** Two switches played in these games were dropped before the
merge, because develop had gained a rule for the same decision:
`LeaderSkipsSharedDraws` (#7617) for #7764's `PriceFixedSymmetricDraws`, and
`BodyBeforeFlash` (#7616) for #7733's `FlashHoldCastsTheRest`.
