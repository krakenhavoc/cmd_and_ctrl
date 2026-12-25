# A plain fog against half the bot's life (#8145, data88)

data88 (#3615) played 24 all-heuristic four-seat precon games on develop
`49b0a01a8` (roll-up 85), seeds 8888000 + 100·t + g. **In seed 8888100
the `blc-peace-offering` seat held Riot Control with its {2}{W} open
through an 18-point attack at 26 life (round 9, priced +0.90) and a
7-point attack at 8 (round 10, −0.36). It died at 1 the next turn with
the card in hand.** Riot Control was offered 79 times that game and never
cast.

**The cause.** #6770's `Config.FogSavesHalfLife` (`half_life_fog.go`) is
the owner's decision of 2026-12-24: cast a fog against an attack that
isn't lethal but costs at least half the bot's life. Its file says the
owner's second decision that day covers every such fog. But
`halfLifeFog` asked for `fullShieldSpell`, which needs
`Purpose.ShieldsController`, and the catalog sets that only on a fog that
also declares something else (Take the Bait, Druid's Deliverance, Peel
Out, Jaheira's Respite). Fog, Holy Day, Moment's Peace and Riot Control
declare `prevent` alone, so they kept `combatDamageSave`'s
`Weights.Life`-a-point price.

**The change.** `Config.HalfLifePlainFogs` (`half_life_fog.go`'s
`plainFog`; off is `heuristic-without:HalfLifePlainFogs`) extends the
half-life price, on the cast and on the hold, to an untargeted
nonpermanent shield spell (`isShieldSpell`) that declares `prevent` and
neither `survive` nor `protect`.

| measurement | result |
|---|---|
| unit tests (`half_life_plain_fog_internal_test.go`) on the new position `judged-42963dc4-1498-s0` | on: Cast Riot Control. Off: pass. At 60 life against the same 18 points, the fog is kept |
| head to head, on vs off, `blc-peace-offering, blc-peace-offering, otc-most-wanted, otc-most-wanted` (each side holds Riot Control), seeds 8145000–015, both seatings, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1` | on 16 / 32, 50.0% (Wilson 33.6–66.4). Deals the same policy won in both seatings: on 1, off 1, 14 split; 12 of 16 deals played out the same in both seatings. Noise |
| `boteval strength --seeds 4` (curated tables, flattened `work/s82-cards` dump) against the pin | identical to develop (roll-up 85, `49b0a01a8`) game for game: 14 / 24 (58.3%, 38.8–75.5%), Elo +58, pairs 6 (current 4, pin 2) / 6 split, 0 stalls |
| strength suite (on roll-up 85; rerun green on roll-up 86) | 2828 → 2829 positions: the new position passes, 0 new misses |

Kept because it removes a clearly wrong decision with no regression in
games or the suite. It is the owner's #6770 rule as written ("covers every
such fog"), applied to the fogs the old test missed.
