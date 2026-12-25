# No regrowth into a hand the cleanup trims (#8136)

`Config.ReturnReadsHandRoom` (`return_hand_room.go`; off =
`heuristic-without:ReturnReadsHandRoom`). On the bot's own turn, an activation
that does nothing but return the bot's graveyard cards to its hand ranks below
the pass when the hand has no room for them through the cleanup (CR 514.1).
The room is the maximum hand size less the cards held, the same source's
returns already on the stack and, before the draw step, the card it draws,
plus one play the bot can still make after paying: a land drop with a land in
hand, or a card the mana left casts. The row shape check is #7579's, now
shared as `toHandOnlyRow`.

## The windows (bot102 audit, develop `a3a4617b7`, roll-up 84)

The audit played 32 all-heuristic four-seat games: lockstep, rotation,
`--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, decision log `all`, and the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| table | seeds |
|---|---|
| T1 `lcc-veloci-ramp-tor, jund-landfall, golgari-reanimator, otc-desert-bloom` | 10200100–107 |
| T2 `m3c-tricky-terrain, selesnya-tokens, group-hug, m3c-eldrazi-incursion` | 10200200–207 |
| T3 `blc-peace-offering, atraxa-superfriends, mkc-revenant-recon, dsc-death-toll` | 10200300–307 |
| T4 `otc-most-wanted, blc-family-matters, lcc-explorers-of-the-deep, esper-control` | 10200400–407 |

mkc-revenant-recon's Phyrexian Reclamation was activated on 11 of its turns,
and 5 of them ended in a discard to hand size:

- **10200303, rounds 7–10:** each turn's last mana returned a creature into
  a hand of six to eight cards. The cleanups discarded Teval's Judgment,
  Disinformation Campaign, Cemetery Reaper, and then Sinister Starfish and
  Cemetery Reaper.
- **10200307, round 9:** three returns were stacked in the upkeep on a hand of
  four, tapping out before the draw. The cleanup discarded Eldrazi Confluence.

Unit board: `TestReclamationWaitsForRoomInHand` checks four cases. A full hand
with the last mana declines. A hand of six in the upkeep declines, since the
draw fills it. A hand of four returns. A full hand with a cast still payable
returns.

## Replay of T3 (all seats on, the branch)

Six of the eight deals are identical: the switch never fires in them.

| seed | Reclamations (seat 1) | own-turn cleanup discards | winner |
|---|---|---|---|
| 10200303 | 5 → 2 | 4 → 0 | seat 1 → seat 1 |
| 10200307 | 6 → 5 | 1 → 0 | seat 2 → seat 3 |

The switch fired in 13 windows on 10200303 and 6 on 10200307. A fresh set of 8
T3 deals in another deck order (seeds 10200300–307, `atraxa-superfriends,
mkc-revenant-recon, dsc-death-toll, blc-peace-offering`) fired it in 2 games.
In those windows the bot held 7–11 cards, and it played a land, cast a card or
passed instead.

## Head to head

Two seats on against two off, both seatings (`on,off,on,off` and
`off,on,off,on`), rotation, lockstep, 16 deals each (seeds 10210300–315, T3 in
the second deck order).

| | games | switch on won | Wilson 95% | same policy both seatings | split | stalls |
|---|---:|---:|---|---|---:|---:|
| T3 | 32 | 16 (50.0%) | 33.6–66.4% | on 0, off 0 | 16 | 0 |

Every deal was won by the same deck in both seatings. The switch changes few
decisions, and none of them moved a result.

## Strength against the pin

`boteval strength --seeds 4` (curated tables, the same dump), develop
`a3a4617b7` against the branch. The two were identical game for game:

| | wins | share | 95% CI | Elo | pairs | stalls |
|---|---:|---:|---|---:|---|---:|
| develop | 14 / 24 | 58.3% | 38.8–75.5% | +58 | 6 (4/2) same, 6 split | 0 |
| branch | 14 / 24 | 58.3% | 38.8–75.5% | +58 | 6 (4/2) same, 6 split | 0 |

The strength suite is 2609 / 2827 on both (judged 2217 / 2435), with 0 new
misses. The pin scores 855.

## Kept, and what the games can't show

Kept: it takes out a decision that is clearly wrong (two mana and 2 life for a
card the cleanup discards) and regresses nothing in games or the suite. The
games can't show it is stronger: only one curated deck runs a to-hand-only
regrowth row, and the switch fires a few times a game in that deck. The room
counts one play after the activation only when the hand or a land drop allows
it. A turn whose remaining cast the bot then declines (a hold) still counts
that play, so some returns past the room stay possible.
