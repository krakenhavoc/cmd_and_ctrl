# A regrowth of a card castable from the graveyard (#7579)

`Config.RegrowthSkipsCastable` (`castable_regrowth.go`): the return of one
of the bot's graveyard cards to its hand is priced at 1 − `FuelRecast` of
the card when the bot can already cast it from the graveyard (see
[bot.md](../bot.md#a-regrowth-of-a-card-castable-from-the-graveyard-7579-s75)).

bot40's graveyard audit found it: 48 all-heuristic four-seat games on
develop `a5a6f1cf6`, four tables of reanimator, recursion and self-mill
decks (four audit-only 100-card lists led by Muldrotha, Karador, Chainer
and Sidisi, beside golgari-reanimator, mono-black-aristocrats,
m3c-graveyard-overdrive, lcc-blood-rites and mkc-revenant-recon), seeds
7750000 + 100 × table + game. In 24 of 186 returns to the hand, the card
taken was already castable from the graveyard.

All runs: `--rotate --lockstep --block-grace 0`, `GOMAXPROCS=1` (#7387),
the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:RegrowthSkipsCastable`, both seatings, on the audit's T0 (aud-muldrotha, aud-karador, aud-chainer, aud-sidisi) and T3 (lcc-blood-rites, aud-muldrotha, mkc-revenant-recon, aud-karador) | 7770000–7770015, 7770300–7770315 | 64 | 34 / 64, 53.1% (41.1–64.8); deals won in both seatings 3 / 1, 28 split |
| `boteval strength --tables precon --seeds 4` against the pin, develop `a5a6f1cf6` then the change | 7780000–7780003 | 48 | 26 / 48 on both, 54.2% (40.3–67.4), Elo +29; all 48 games the same winner on the same turn |

The suite is 2092 / 2549 on both (pin 767), with the same misses.
`TestRegrowthTakesTheCardItCannotCastFromTheGraveyard` (Greenwarden's
enters trigger, Woe Strider with its escape against Cemetery Reaper) fails
with the switch off, and its last case guards a Woe Strider the bot cannot
cast from the graveyard. The games cannot tell it from noise. It is kept
because it removes a clearly wrong decision with no regression in the games
or the suite.
