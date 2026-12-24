# A second clamp's kill draws for both clamps (#8007, S75)

`Config.ClampCountsHostDraws` (`clamp_host_draws.go`; off =
`heuristic-without:ClampCountsHostDraws`). A clamp's equip that kills its new
host (`clampDrawValue`) is priced by the equipping clamp's draws plus those of
every other clamp the bot already has on that host. Each one's "whenever
equipped creature dies" trigger fires on the same death.

**The window.** judged66's blind window `T1-04`: seed 6666103 (T1:
`otc-grand-larceny, blc-family-matters, lcc-veloci-ramp-tor, dsc-death-toll`),
round 14. heuristic3 is at 8 life with a hand of five lands. It controls two
Skullclamps, one of them on Ukkima, Stalking Shadow (3/1). The second clamp
onto Ukkima draws four cards, and Ukkima's leave trigger drains 4. Develop
priced it as two cards at −0.40 and equipped Nashi, a host it did not kill
(+0.35). It then passed with both killing equips still offered (seq 2612,
2616 and 2628). The branch picks the kill at +1.10.

| measurement | develop `0af10d778` | branch |
|---|---|---|
| `judged-71f94594-2612-s3` (new, `judged`/`activate`/`miss`) | misses (Nashi) | passes (Ukkima, +1.10) |
| strength suite | 2547 / 2776 (the new position its one new miss) | 2548 / 2776, 0 new misses; pin 837 |
| `boteval strength --seeds 4` vs the pin (curated) | 16 / 24 (66.7%, 46.7–82.0), Elo +120 | identical, game for game |
| head to head (`boteval strength --baseline heuristic-without:ClampCountsHostDraws`, T1's lineup, seeds 8007000–007, each deal in both seatings, turn budget 40) | | 8 / 16, 50.0% (28.0–72.0), Elo +0; pairs 0 same / 8 split, 0 stalls |

Two clamps on one creature are rare in singleton Commander: here the second
Skullclamp was one Gonti, Canny Acquisitor took from an opponent. So games
can't show the change. The case for it is the window: four cards for one
creature is the trade Skullclamp is played for.

Tests: `TestSecondClampCountsTheFirstClampsDraws` (on: the equip; off: pass)
and `TestSecondClampIgnoresAnOpponentsClamp`.
