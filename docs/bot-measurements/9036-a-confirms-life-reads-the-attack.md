# A confirm's life cost reads the attack coming (#9036, S75)

`Config.ConfirmLifeReadsAttack` (`heuristic/confirm_life_attack.go`; the bot
page is [sacrifices.md](../bot/sacrifices.md), beside Sylvan Library's pick).
It made no difference to the win rate. It fixes a price that was plainly
wrong.

## The window

look10's audit (the #8362 look-ahead series): 24 four-seat heuristic games on
the three nightly curated tables, develop `8c7b8652a`, seeds
1010000–1010007, `--lockstep --rotate`. Sylvan Library paid 4 life ten times.

- Seed 1010000, round 8: the mono-green-stompy seat paid 4 at 12 life to keep
  a Forest. heuristic1 then swung eight creatures at it, "all-in for the
  kill". Two were chumped, and it died at exactly 0. At 12 it lives on 4.
- The confirm priced the 4 points at the bot's life now:
  `LifeCostValue(12, 4)` is 1.28 against the `LifePayoff` proxy's 1.40, so
  "Pay 4 life" scored 1.12 over the decline's 0.5.

With the switch on, the life is charged at the total the strongest
opponent's attack leaves, as #7117 charges an activated row's
(`declared_life.go`'s `attackReach`). At 12 facing a reach of 8 that is 4
points paid at 4, and the card goes back on top.

`TestSylvanLibraryLifeReadsTheAttackComing`: at 12 life with two 4/4s across
the table the bot puts the card back, and with the switch off it pays. At 12
facing nothing, and at 30 facing the same board, it pays either way.
`TestSylvanLibraryLifeOnAnExtraTurnIsUnchanged`: with the bot's own extra
turn next it pays at 12.

## Head to head

`boteval strength --baseline heuristic-without:ConfirmLifeReadsAttack
--seeds 48 --seed 1000`, the three curated tables, 48 deals × 2 seatings:

| table | games | on | off | share | 95% CI | Elo |
|---|---:|---:|---:|---:|---|---:|
| mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats | 96 | 48 | 48 | 50.0% | 40.2–59.8 | +0 |
| mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons | 96 | 47 | 49 | 49.0% | 39.2–58.8 | −7 |
| mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters | 96 | 48 | 48 | 50.0% | 40.2–59.8 | +0 |
| all | 288 | 143 | 145 | 49.7% | 43.9–55.4 | −2 (−42 to +38) |

Deals the same policy won in both seatings: 0 on, 1 off; 143 split. Only the
two Sylvan Library decks (simic-ramp, mono-green-stompy) can reach the
window, and only below about 20 life with a board across the table, so the
switch almost never decides a game.

## Against the pin and the suite

`boteval strength --seeds 4` against the pin (`7f9090ce8b6f`), on this branch
and on develop `8c7b8652a`: the same winner on the same turn in all 24 games
(13 of 24, 54.2%, 95% CI 35.1–72.1 on both). The strength suite is 2766 of
2958 on both, with 0 new misses.

## Verdict

On. It is neutral in games, and it removes a clearly wrong payment: 4 life
into a board that reaches 8, at 12. What it cannot show is how often the
window comes up: two of the twelve curated decks run Sylvan Library, and the
payment only matters once the next attack can reach the lower total. The
other half of the Sylvan Library problem, that any card is bought at the
same life above 10 whatever it is, is #9039.
