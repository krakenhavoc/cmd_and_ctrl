# The block counts death triggers, and chumps now (#6791, S75)

Two block switches, each head to head against its own arena variant:
`boteval strength --no-suite --seeds 8 --seed 6791000`, both seatings,
rotated, lockstep, no stalls, on three tables with death payoffs
(mardu-vampires, lcc-blood-rites, orzhov-aristocrats, selesnya-tokens;
mono-black-aristocrats, mardu-vampires, gruul-counters, selesnya-tokens;
lcc-blood-rites, orzhov-aristocrats, simic-ramp, mono-white-weenie).

| switch (variant) | seeds | games | today's heuristic won | deals won both seatings |
|---|---|---:|---|---|
| `BlockDeathTriggers` (`heuristic-deathtriggerblind`) | 6791000–6791007 | 48 | 23, 47.9% (34.5–61.7), Elo -14 | 0 / 1, 23 split |
| `BlockChumpNow` (`heuristic-chumpnextturn`) | 6791000–6791007 | 48 | 24, 50.0% (36.4–63.6), Elo +0 | 0 / 0, 24 split |

Neither shows a difference. The suite is 2052 of 2502 with
`BlockDeathTriggers` alone, as on develop, and 2053 with both:
`judged-ff7f3bc2-1933-s3` passes and leaves `known-misses.txt`, and no
other position changes. `BlockDeathTriggers` also keeps the bot chumping at
Dn-9027 (`judged-422b22be-2040-s3`) with `BlockNextAttack` off
(`TestDn9027SeesTheDeathTriggers`).

## Five lands and nothing by turn four (#7480)

`Config.KeepFloodNeedsCast` (`mulligan.go`): on the free mulligan, a hand
at the `KeepMaxLands` ceiling whose lands cast no spell in it by turn
four is mulliganed. bot28's audit found one in 714 windows: seed 7562003
kept five Forests, Old Gnawbone and Acidic Slime and cast nothing on its
first three turns. `mulligan_flood_test.go` holds that hand, a four-drop
of the wrong colour, and the keeps (a four-drop, four lands, a mulligan
that costs a card).

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-keepflood` (mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons; simic-ramp, jund-landfall, gruul-counters, golgari-reanimator), both seatings, lockstep | 7570000–7570005 | 24 | 12 / 24, 50.0% (31.4–68.6), Elo +0; pairs 0 / 0 / 12 split |
| `boteval strength --tables precon --seeds 4` against the pin, develop then the branch (#7480 and #7501 together) | 7572000–7572003 | 48 | 27 / 48 on both, 56.2% (42.3–69.3), Elo +44, pairs 7 / 4 / 13; every game the same winner, one three turns sooner |

No suite position changes. The games cannot tell it from noise. It is
kept because it removes a clearly wrong keep.

## A draw-step tax against the main phase it costs (#7501)

`Config.TaxReadsMainPhase` (`tax_main_phase.go`): Smothering Tithe's {2}
in the bot's draw step is weighed against the casts its main phase would
make, priced as casts (`valueOf`, `bestSet`), with the land drop and
Carpet of Flowers' mana added after the tax. `judged-b0b81a40-684-s1`
(seed 7565904, round 4, copied from `feat/bot-r11-judged47-1`) passes: it
declined for a Seize the Spoils the {2} did not cost, then cast nothing.
A first version also weighed the commander, and paid in
`judged-48b4d713-2202-s1` and `judged-a4c9ed68-1393-s2`, where the
commander stood in for the hand's cast; it is left out, as before.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-taxflat` on two tables with four Smothering Tithe decks (esper-control, simic-ramp, mono-red-aggro, mono-black-aristocrats; orzhov-aristocrats, boros-voltron, mono-green-stompy, mono-white-weenie), both seatings, lockstep | 7571000–7571005 | 24 | 12 / 24, 50.0% (31.4–68.6), Elo +0; pairs 0 / 0 / 12 split |
| `boteval strength --tables precon --seeds 4` against the pin | 7572000–7572003 | 48 | as in #7480's section above |

No other suite position changes. No built-in deck holds Carpet of
Flowers, and the games cannot tell the change from noise. It is kept
because it removes a clearly wrong decision.

## A chump gives way to a calm trade (#7502)

`Config.BlockCalmTrade` (`block_calm_trade.go`): when the bot lives through
this combat without blocking, a chump that kills nothing gives way to the same creature's
trade with another attacker. `judged-cb763da2-1393-s0` is not in the
suite: neither the position nor its `ta11c` decks are on any branch, so
`block_calm_trade_test.go` rebuilds the window from the issue.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-chumpovertrade` (mono-red-aggro, gruul-counters, simic-ramp, boros-voltron; selesnya-tokens, mono-black-aristocrats, esper-control, mono-green-stompy), both seatings, rotated, lockstep | 1700000–1700005 | 24 | 11 / 24, 45.8% (27.9–64.9), Elo -29; pairs 0 / 1 / 11 split |

On develop `a887758325` the suite agrees on 2052 positions before and
after, and no block position changes. The games cannot tell it from noise.

## A sacrifice keeps the granter (#7498)

`Config.SacrificeKeepsGrants` (`sacrifice_grant.go`): a sacrifice pick is
charged for the keywords, and on an edict the anthems, the creature gives
the bot's others. `judged-539f16f6-1304-s3` is not on any branch;
`sacrifice_grant_test.go` rebuilds it for both kinds of prompt.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-sacgrantblind` (orzhov-aristocrats, mono-white-weenie, gruul-counters, mono-black-aristocrats; mono-black-aristocrats, mono-green-stompy, orzhov-aristocrats, gruul-counters), both seatings, rotated, lockstep | 1700100–1700105 | 24 | 12 / 24, 50.0% (31.4–68.6), Elo +0; pairs 0 / 0 / 12 split |

The binary held all four judged47 follow-ups (#7502, #7498, #7499,
#7500). No suite position changes.

## An attack counts its own sweep (#7499)

`Config.AttackCountsOwnSweep` (`attack_sweep.go`): the creatures an
attacker's own attack trigger kills do not block it and are priced as
kills. `judged-eb7fca4d-1025-s3` is not on any branch;
`attack_sweep_test.go` rebuilds the choice between the two seats.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-attackersweepblind` (mono-red-aggro, gruul-counters, simic-ramp, boros-voltron; mono-white-weenie, mono-green-stompy, mono-red-aggro, izzet-spellslinger), both seatings, rotated, lockstep | 1700200–1700205 | 24 | 12 / 24, 50.0% (31.4–68.6), Elo +0; pairs 0 / 0 / 12 split |

No curated deck holds a card that declares such a trigger, so the games
only show that nothing else moved. No suite position changes.

## A trigger's target at low life (#7500)

`Config.LowLifePicks` (`low_life_picks.go`): at 10 life or less a pick is
charged for a sacrifice ward's death drain and prefers the creature whose
attack kills the bot next. `judged-76e76d36-1566-s3` is not on any branch;
`low_life_picks_test.go` rebuilds it, with the ward and the turn order
each alone.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-lowlifepickblind` (orzhov-aristocrats, mono-white-weenie, simic-ramp, mono-black-aristocrats; esper-control, mono-red-aggro, mono-black-aristocrats, gruul-counters), both seatings, rotated, lockstep | 1700300–1700305 | 24 | 12 / 24, 50.0% (31.4–68.6), Elo +0; pairs 0 / 0 / 12 split |

No curated deck holds Vein Ripper. One suite position changes its answer
and still agrees: `judged-32017786-1549-s2` picks Valgavoth, Harrower of
Souls over Kynaios and Tiro of Meletis.
