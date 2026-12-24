# #7811: Everflowing Chalice counts its kicks

**Change.** `Config.RockCountsCastCounters` (`cast_counter_mana.go`; off is
`heuristic-without:RockCountsCastCounters`). The card's purpose now says how
many charge counters its cast puts on it: `entry_counters`' `amount_per_kick`
is new and additive, beside `amount_is_x`. A cast of a mana permanent whose
computed tap row reads those counters is then priced at the mana they make:
the ramp premium, the idle-rock pick, the turn plan's mana and the lookahead's
mana. An unkicked Chalice makes no mana, and the turn plan no longer counts it
as one free mana. Kicked casts are not plan members, so before this change
the plan saw only the unkicked one.

**Games.** Head to head against the switch off, on three four-seat precon
tables that hold a Chalice. Both seatings, 16 games each, the same seeded
deals for both. Lockstep, rotation, `--block-grace 0`, turn budget 40,
`GOMAXPROCS=1`, develop `e243a22fb` (roll-up 64).

| Table | Seeds | Games | With the switch | Wilson 95% | Same deal won in both seatings (with / without) |
|---|---|---:|---:|---|---|
| m3c-eldrazi-incursion, lcc-explorers-of-the-deep, dsc-jump-scare, dsc-death-toll | 7811000–015 | 32 | 16 (50.0%) | 33.6–66.4% | 0 / 0 |
| blc-family-matters, mkc-blame-game, m3c-creative-energy, otc-grand-larceny | 7811100–115 | 32 | 16 (50.0%) | 33.6–66.4% | 0 / 0 |
| otc-quick-draw, m3c-eldrazi-incursion, m3c-creative-energy, otc-desert-bloom | 7811200–215 | 32 | 19 (59.4%) | 42.3–74.5% | 4 / 1 |
| **All** | | **96** | **51 (53.1%)** | **43.2–62.8%** | **4 / 1** |

The null rate is 50%: two seats with the switch and two without. The win rate
is within noise. The decisions are not:

| Chalice casts | Unkicked (no counters) | Kicked |
|---|---:|---:|
| with the switch | 0 | 6 |
| without | 18 | 0 |

**Strength suite.** 2364 of 2754 on `e243a22fb`, the same with the switch on
and off (pin 821), with no new miss. Rebased on `4cb74a090` (roll-up 65) it is
2365 of 2754, develop's own count.

**Kept** because it removes a clearly wrong decision, a rock that makes no
mana, with no loss in games or in the suite. The games can't show what the
Chalice's mana is worth later in a game, because the decks hold one copy.
