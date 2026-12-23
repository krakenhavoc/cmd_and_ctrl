# Nothing exiled with it: Currency Converter (#7459, S75)

judged44's `judged-36d18f18-797-s0` tapped Currency Converter to put away
a card exiled with it when none was. Two things were missing. The
Converter's exile didn't stamp `Card.ExiledWith`, so the view never showed
the link; now it does, and so does Bag of Holding's. And nothing said the
row is empty without one: `Purpose.NeedsExiledCard` (wire
`needs_exiled_card`) now does, on Currency Converter, Cold Storage,
Endless Sands, Northampton Farm, Sisters of Stone Death and Synod
Sanctum. `Config.RefuseEmptyCopyRows` reads it, so there is no new switch.
A row over cards its controller may not look at doesn't declare it,
because the view hides their link.

The position itself is on no branch, so the window is
`TestAConverterWithNothingExiledIsNotTapped`, which fails with the switch
off. `judged-0464eb34-1318-s0`, where the tap was right, still passes: its
frozen view predates the field.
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

## A tutored wipe that kills through the bot's drains (#6610, S75)

`Config.TutorSeesWipeKills` (`tutor_wipe_kill.go`; off is the arena's
`heuristic-tutorwipeblind`; see [bot.md](../bot.md)) credits a wipe named out
of a library with the seats the bot's own death drains then kill.
`judged-ea817602-1673-s2` (Syr Konrad, the Grim and eight other creatures
out, heuristic0 on 7) takes Damnation over Wurmcoil Engine and leaves
`known-misses.txt`. `tutor_wipe_kill_test.go` holds the window and its
guards: one death short, no mana for the wipe, an opponent's Konrad, an
indestructible creature and a seat its own drain keeps alive.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-tutorwipeblind` (mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats; mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters; golgari-reanimator, mono-black-aristocrats, mardu-vampires, simic-ramp), both seatings, rotated, lockstep | 6610000–6610007 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |

The suite is 2053 of 2502 against develop `30d304d08`'s 2052 (pin 750); no
other position changes. The games cannot tell it from noise: every deal
split. It is kept because it removes a clearly wrong decision with no
regression in the games or the suite.
