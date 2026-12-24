# Activations that do nothing on this board (#7613, S75)

Nine judged positions spent mana on an activated ability that did nothing.
The bot priced the row, or its target, and never asked whether the board
made it empty. Two switches and one declaration change that. The rules are in
[bot.md](../bot.md#an-activation-that-does-nothing-on-this-board-7613-s75).

- `Config.RefuseEmptyWhen` (`empty_when.go`) reads the new `empty_when`: an
  animated land that can't fight this turn, a self-copy under an earlier
  one on the stack, +1/+1 counters on a noncreature, a loot with no hand.
- `Config.MillNeedsPlan` (`mill_plan.go`) reads the new `target_mills` and
  `mill_plan`: no mana goes into an opponent's library unless the bot shows a
  mill plan or the library runs out within eight turns.
- Forger's Foundry declares `needs_exiled_card`, which
  `Config.RefuseEmptyCopyRows` (#7439, #7459) already reads.

## Strength suite

`boteval strength --no-games`: 2173 of 2639 before, 2179 after, 0 new misses.
The nine frozen views gained only the fields the catalog now sends for the
card in question.

| position | before | now |
|---|---|---|
| `judged-14a6038e-621-s0` | Ozolith's counter on itself | passes: Mind Stone |
| `judged-5beb7d33-1551-s3` | a second Lazav copy | passes |
| `judged-c592e9ab-1878-s1` | Geier Reach with no hand | passes |
| `judged-ed701d2a-1511-s1` | Nephalia Drownyard | passes |
| `judged-14c6820c-1537-s3` | Nephalia Drownyard | passes |
| `judged-f7132d57-1226-s2` | Nephalia Drownyard | passes: Pitiless Plunderer |
| `judged-40c65b80-1701-s1` | Forger's Foundry | still a miss: it passes, and the label wants Raul's free tap |
| `judged-36d18f18-797-s0` | Currency Converter | still a miss: it taps Millikin, and the label wants a pass |
| `judged-f1de7fdc-1591-s2` | Cactus Preserve | still a miss: it passes, and the label wants Thought Vessel |

The bad activation is gone from all nine. To look for side effects, the new
fields were also written into every frozen view that holds a matching row or
card (701 views, a temporary copy). Turning each switch off changed a decision
in seven positions, all of them in the table above.

## Games

`boteval strength --no-suite --current heuristic --baseline
heuristic-without:<Switch>`, lockstep, rotation, both seatings, turn budget
60. The tables were picked because their decks hold the affected cards.

| switch | tables | seeds | games | result |
|---|---|---|---:|---|
| `MillNeedsPlan` | mkc-revenant-recon, otc-grand-larceny, mkc-deep-clue-sea, lcc-ahoy-mateys | 1000–1023 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `RefuseEmptyWhen` | the same table; otc-most-wanted, otc-quick-draw, mono-red-aggro, gruul-counters | 1000–1011 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |

The games can't tell either switch from noise. Every pair split, and in all but
one pair of each run both games ended on the same turn, so the switches
rarely matter in play. No game was a mill deck's, so the plan exception is held
only by `mill_plan_test.go`.

## Why it is kept

Each refused activation is a clear waste, and no measured decision got worse.

Left out: X and counted mills (Sands of Delirium, Keening Stone), and mills
that come with another effect. They declare nothing and keep their price.
