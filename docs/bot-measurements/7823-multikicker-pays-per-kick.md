# #7823: a multikicker's entering payoff, once per kick

**Change.** `Config.PriceKickedEach` (`kicked_each.go`; off is
`heuristic-without:PriceKickedEach`, which takes the new declaration off the
view). A purpose may now declare `Kicked` with `KickedEach` (wire
`kicked_each`, additive) on a card whose one optional cost is a multikicker.
The kicked purpose is then added once for each paid kick. A kicked graveyard
return of one creature card to the battlefield is allowed there, and it is
priced as a Class level's return is (`graveyardReturnValue`). Wolfbriar
Elemental declares its 2/2 Wolf; Marshal's Anthem declares its creature card
back.

**Games.** Head to head against the switch off, both seatings, the same
seeded deals for both. Lockstep, rotation, `--block-grace 0`, turn budget 40,
`GOMAXPROCS=1`, develop `4cb74a090` (roll-up 65). Each card is one copy in a
99-card deck, so the 1v1 mirrors put it in both hands far more often.

| Table | Seeds | Games | With the switch | Wilson 95% | Same deal won in both seatings (with / without) |
|---|---|---:|---:|---|---|
| mono-green-stompy mirror, 1v1 | 7823200–259 | 120 | 58 (48.3%) | 39.6–57.2% | 0 / 2 |
| otc-desert-bloom mirror, 1v1 | 7823300–359 | 120 | 64 (53.3%) | 44.4–62.0% | 4 / 0 |
| mono-green-stompy, esper-control, mono-red-aggro, orzhov-aristocrats | 7823000–015 | 32 | 16 (50.0%) | 33.6–66.4% | 0 / 0 |
| otc-desert-bloom, otc-quick-draw, m3c-graveyard-overdrive, mkc-deadly-disguise | 7823100–115 | 32 | 16 (50.0%) | 33.6–66.4% | 0 / 0 |

The null rate is 50% at both table sizes, because half the seats have the
switch. No table moves past noise. The two four-seat tables played the same
games with and without the switch: each card was cast once, with no kick
affordable. The decisions:

| Casts | Unkicked | Kicked once | ×2 | ×3 |
|---|---:|---:|---:|---:|
| Wolfbriar Elemental, with the switch | 0 | 5 | 7 | 11 |
| Wolfbriar Elemental, without | 15 | 0 | 0 | 0 |
| Marshal's Anthem, with the switch | 6 | 8 | 5 | 2 |
| Marshal's Anthem, without | 13 | 0 | 0 | 0 |

Each of the Anthem's six unkicked casts with the switch on came in a window
that offered no kick. Where kicks were offered, the switch never paid for more
of them than the graveyard had creature cards to return.

**Strength suite.** 2365 of 2754 with the switch and without it (pin 821),
with no new miss. `judged-643d1bf9-495-s2` stays a known miss: its board was
captured before Wolfbriar declared its Wolf, so its hand card carries no
purpose. `TestWolfbriarPaysItsKicks` replays that window with the
declaration.

**Kept** because it removes a clearly wrong decision (a multikicker with
nothing bought for the kicks) with no loss in games or in the suite.
