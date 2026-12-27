# A hand row that discards its card pays for the card (#8649)

2026-12-27 UTC, develop `ad95f922e` (roll-up 128) plus the branch. Switch:
`Config.PriceHandDiscardRows` (`hand_discard_row.go`). Card data: the
`work/s82-cards` dump with its `reversible_card` printings flattened.

## What changed

An ability activated from the hand (cycling, channel, Radiant Solar's discard,
Faerie Macabre) has no battlefield source, so the activation price never read
its row: the declared purpose on the hand card's `zone_abilities` went unread,
the move took the flat `ActivateBase` (+0.50) plus its targets, and nothing was
charged for the card it discards. With the switch on the row's price is the
old one, plus its declared purpose when the Config prices it, less
`discardsCost` for the card, with `selfReplacingDiscard`'s cycling discount.
Cycling's declared draw counts a card back, so a cycler stays near even: a
spare or dead card cycles, a castable six-drop doesn't. A refusal or other
verdict of the activation price is kept as it is.

`TestCyclingWaitsForTheMainPhase` (#5484's Shark Typhoon window) now runs with
the switch off. It tests the wait for the main phase, and with the switch a
castable six-mana card whose cycling declares only a draw is not cycled at all.

## Unit positions

| position | off | on |
|---|---:|---:|
| Radiant Solar in hand, two Plains, turn 5, purpose none or `value` | discard +0.50, chosen | pass |
| Otawara, Soaring City the only land in hand, turn 4, channel at a 2/2 | +3.98 | +1.48, the land is played |
| cycling a 1/1 for one on turn 10 | +0.50 | +0.50 |
| cycling a castable 6/6 for six on turn 10 | +0.50 | −5.80 |

## Games

| measurement | without the switch | with it |
|---|---|---|
| `mono-blue-artifacts, esper-control, simic-ramp, boros-voltron`, seeds 21442000–003, decision log | — | 10 decisions price a hand row with the switch; one picks it: Raffine's Tower cycled on turn 4 with two other lands in hand (+1.40 over Commander's Sphere's +0.81) |
| head to head on that table, two seats on and two off, then the seats swapped, seeds 21442000–015 | — | on 16 / 32 games (50.0%, Wilson 33.6–66.4); **15 of 16 deals identical in both seatings**, the same deck won all 16 |
| `boteval strength --seeds 4 --baseline heuristic-without:PriceHandDiscardRows` | — | 12 / 24 (Elo +0, −136 to +136); all 12 pairs split by deck: no game changed |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 14 / 24, Elo +58 | **identical game by game** (24 of 24) |
| strength suite | 2760 / 2956 | 2760 / 2956, 0 new misses |

The curated decks hold few hand rows, so the games can't show a win-rate
change. They show no regression.
