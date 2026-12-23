# Lands a spell untaps (#6767, `Config.PlanLandRefunds`)

One window of the issue, `judged-baaf2a72-962-s3`: four mana, Frantic
Search and Talrand in hand, and the bot cast Reality Shift. The turn plan
now counts the lands a spell untaps as mana back, and the bot casts
Frantic Search first. The plan's second member is Reality Shift, which
the scorer prices above Talrand, but it is also the cheapest card in that
hand to discard (2.00, then Tower Winder 2.43, Talrand 3.50), so what the
bot casts next turns on the two cards it draws.

**Frozen view refreshed.** That one position's Frantic Search gained
`"refunds_lands": 3`, additive, checked by stripping it and comparing
bytes. The other positions that hold such a card were left as they were,
so they still score a view without the field. With the field set in
memory on the 127 that hold one in a hand, on the battlefield or on the
stack, switch on against off:

| Position | Changes to | Outcome |
|---|---|---|
| `judged-baaf2a72-962-s3` | Frantic Search first | miss to pass |
| `judged-29aa56f7-757-s1` | Frantic Search ahead of Wurmcoil Engine | miss either way |

**A paid sweep goes first.** Before that rule the comparison also turned
`judged-2d9fb3ec-1804-s0` from a pass to a miss: Frantic Search went ahead
of the overloaded Mizzium Mortars that nine lands already paid for. The
Mortars is among that hand's cheapest cards to keep (2.00, above only
Strike It Rich 1.00 and the Island 0.30), so the Search would likely have
discarded the sweep the plan was built on.
`TestFranticSearchStaysBehindAPaidSweep` sets the field in memory. The
wider rule, never ahead of any paid member cheap enough to be discarded,
would undo `judged-baaf2a72-962-s3`, where Reality Shift is one.

**Arena.** 20 lockstep games on `simic-ramp` (one Frantic Search, one
Peregrine Drake), two seats against two `heuristic-nolandrefunds`, seed
6767, rotated, before the sweep rule: 10 wins each. That is too few to say anything about
strength. The decision logs, some cut short at their size cap, show 17
casts of Frantic Search with the switch and 4 without, and 11 of
Peregrine Drake against 5.

## Loyalty a planeswalker cannot use (#6665)

`Weights.SpareLoyalty` (`spare_loyalty.go`): a loyalty counter past the
planeswalker's dearest fixed minus and one more, and past its starting
loyalty, is worth 0.20 instead of `Weights.Loyalty`'s 0.40. Every other
counter keeps its price, and so does a planeswalker with a −X ability.
`judged-cb835e6b-1380-s3` (The Aetherspark on 31 loyalty) draws two cards
with the −5 and leaves `known-misses.txt`; the pin still takes the +1.
Its frozen view was given the one field a live view now carries, the −5's
declared draws. `spare_loyalty_test.go` holds the window, a planeswalker
at or under its dearest minus, and the −X exception.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-loyaltyflat` on two tables with atraxa-superfriends (jund-landfall, atraxa-superfriends, group-hug, dimir-ninjas; atraxa-superfriends, selesnya-tokens, blc-family-matters, m3c-tricky-terrain), both seatings, rotated, lockstep | 966500–966519 | 80 | 39 / 36 / 5 stalls, 52.0% of 75 decided (40.9–62.9), Elo +14; pairs 2 / 0 / 34 split, 4 with a stall |
| `boteval strength` on the first of those tables against the pin, `heuristic-loyaltyflat` then today's heuristic | 966700–966707 | 16 | 7 / 16, 43.8% (23.1–66.8) → 7 / 15 decided, 46.7% (24.8–69.9); 15 of 16 games the same result, 13 of them on the same turn; the undecided game ended with no single survivor |

All 5 stalls are Liliana, Dreadhorde General's −9: a seat owes her "one
permanent of each type" choice and is offered no legal move (#7521). The
same stall happens at a table of four `heuristic-loyaltyflat` seats (seed
966512, the first table).

The suite is 2050 of 2502 with the switch on and 2049 with it off (pin
750); no other position changes. The games cannot tell it from noise. It
is kept because it removes a clearly wrong decision with no regression in
the games or the suite.

## A clash's top or bottom (#7481)

`Config.PriceClashKeep` (`clash_value.go`) answers the bot's own clash
question as a scry of the revealed card
([bot.md](../bot.md#a-clashs-top-or-bottom-7481-s75)). Off, as the arena's
`heuristic-clashtop`, every answer is unrecognised and the card stays on
top: data51's logged replays answered all 12 clash questions "top", Sunken
Ruins on a ten-land board with seven cards in hand among them (seed
7543050, turn 14). `TestClashBottomsALandTheBotDoesNotNeed` pins that board
with the switch on and off, and `TestClashKeepsACardWorthDrawing` keeps a
card worth drawing on top when the question also reports the other
clasher's choice.

Only `ta11k-08-wubrg` (tapaudit11's audit deck, built into the measuring
binary only) holds a clash card, Revive the Fallen, so the tables below
seat it.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-clashtop`, four tables holding `ta11k-08-wubrg`, both seatings, rotated | 7546000 + 100·table, 16 deals | 128 | 64 / 64, 50.0% (41.5–58.5), Elo +0; pairs 1 / 1 / 62 |
| data51's two pin tables holding `ta11k-08-wubrg`, develop then the branch | 7540100, 7540300 (16 deals each) | 64 | 39 / 64 → 40 / 64; 63 games the same winner, one flip toward today's bot (7540304 B) |
| `boteval strength --seeds 8` against the pin, develop then the branch | 1000–1007 | 48 | identical: 25 / 48, 52.1% (38.3–65.5), Elo +14; all 48 games the same winner on the same turn |

The suite is 1982 of 2404 on both (pin 732), with no new miss. The card
is rare, so the games cannot tell the fix from noise; it is kept because
it removes a clearly wrong answer with no regression.

## Duneblast keeps the bot's best creature (#7485)

`Config.DestroyRestKeepsBest` (`destroy_rest.go`) prices the bot's own
"choose up to one creature; destroy the rest" by what each answer spares
(see [bot.md](../bot.md)). Off, as the arena's `heuristic-destroyrestnone`,
every answer is unrecognised and "choose nothing" wins: on data51's seed
7540203, seating B, turn 14, the caster destroyed its own Ironsoul
Enforcer, Scuttling Doom Engine and ten other creatures with the rest.
`TestDuneblastKeepsTheBotsBestCreature` pins that board with the switch on
(Ironsoul Enforcer or Scuttling Doom Engine kept) and off (nothing kept),
and `TestDuneblastNeverSparesAnOpponentsCreature` keeps nothing when only
an opponent's creature and an indestructible one of the bot's own are on
offer.

Only `ta11k-07-wubrg` (tapaudit11's audit deck, built into the measuring
binary only) holds Duneblast, so the tables below seat it.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-destroyrestnone`, four tables holding `ta11k-07-wubrg`, both seatings, rotated | 7547000 + 100·table, 16 deals | 128 | 62 / 66, 48.4% (40.0–57.0), Elo −11; pairs 0 / 2 / 62 |
| data51's pin table holding `ta11k-07-wubrg`, develop then the branch | 7540200–7540215 | 32 | identical: 17 / 32, every game the same winner |
| `boteval strength --seeds 8` against the pin, develop then the branch | 1000–1007 | 48 | identical: 25 / 48, 52.1% (38.3–65.5), Elo +14; all 48 games the same winner on the same turn |

The two pairs won both ways by the switch-off side (7547203 and 7547213,
table 2) replay one game at a time, and both first differ at Duneblast:
the switch keeps the caster's commander, Azlask, the Swelling Scourge
(+7.9, every other answer lower), where the switch-off side keeps nothing.
Both picks with the switch are sound, and both games are lost later. The
suite is 1982 of 2404 on both (pin 732), with no new miss. The card is
rare, so the games cannot tell the fix from noise; it is kept because it
removes a clearly wrong answer, a sweep that kills its caster's whole
board, with no regression.

## A late rock that pays for this turn's other cast goes first (#7484)

`Config.PlanRockFundsSet` (`plan_rock_funds.go`) counts a late mana rock
(priced below zero, no open deficit) at 0.10 in a turn-plan pair the bot
can pay for only with the rock first (see [bot.md](../bot.md)). Off, as the
arena's `heuristic-rockfundsnothing`, judged46's `judged-1f906a25-1648-s3`
(seed 7545100, otc-most-wanted, round 8) cast Vihaan, Goldwaker (+4.15)
over Arcane Signet then Vihaan (+3.95) with two Swamps, a Mountain and
Commander's Sphere open, and the Signet was stranded. The lift is held to a
pair whose other cast adds no mana, is not a declared sweep and is not an
instant the plan may hold: with longer sets, or a sweep, five judged and
counted positions (Sai, Treasure Cruise, The Great Henge, Damn, Olivia's
Wrath) lost their main cast to a rock, and the gated
`harrow-sacrifices-the-tapped-land` cast Talisman of Curiosity before Harrow.
`TestRockThatPaysForTheOtherCastGoesFirst` pins the Vihaan board with the
switch on and off; `TestRockWhoseManaGoesUnspentStaysOut` and
`TestRockFundsOnlyAPair` are the guards.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-rockfundsnothing`, judged46's T1 (mkc-blame-game, blc-squirreled-away, m3c-tricky-terrain, otc-most-wanted) and T6 (otc-quick-draw, dsc-death-toll, m3c-eldrazi-incursion, mkc-revenant-recon), both seatings, rotated, lockstep, `--block-grace 0` | 7548000–7548015, 7548100–7548115 | 64 | 33 / 31, 51.6% (39.6–63.4), Elo +11; pairs 3 / 2 / 27 split |
| `boteval strength --tables precon --seeds 4` against the pin, switch on and off | 7549000–7549003 | 48 | on 25 / 48, 52.1% (38.3–65.5), Elo +14; off 26 / 48, 54.2% (40.3–67.4), Elo +29; 4 games differ, 1 changed winner |
| strength suite on develop `3fbdfe47d`, switch on and off | | 2502 | 2050 against 2049 (pin 750): `judged-29098c95-687-s2` (Arcane Signet before Sanguinary Priest) passes and leaves `known-misses.txt`; no new miss |

On develop `ce1af8167` with judged46's 25 positions (`feat/bot-r11-judged46-1`)
added, the suite is 2050 of 2501 and `judged-1f906a25-1648-s3` passes. The games cannot tell the fix
from noise. It is kept because it removes a clearly wrong decision, a rock
stranded by the cast it would have paid for, with no regression in the
games or the suite.
