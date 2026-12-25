# A body cast in place of its own castable wipe (#8078)

`Config.HeldSweepChargesBody` (`held_sweep_body.go`; off =
`heuristic-without:HeldSweepChargesBody`). In the bot's own main phase, with
the stack empty, a permanent cast is charged the share of its body that a
sweep in hand removes whole, times its permanent value. That applies when the
sweep:

- is offered and payable now,
- can't be paid beside the body (when both can, #6710's plan already casts
  the wipe first),
- and is priced at 4.0 (`heldSweepWorth`) or more in its best cast on offer,
  as `valueOfCast` prices it.

A partial sweep (Kindred Dominance) and a sweep at X charge nothing.

## The windows (bot88 audit, develop `99ec60b66`)

The audit used the same 32 games as #8077: four wipe-heavy tables, seeds
8800100–107, 8800200–207, 8800300–307 and 8800400–407, lockstep, rotation,
`--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, and the flattened
`work/s82-cards` dump. In four windows the bot cast its commander with a
castable wipe in hand, and that wipe killed the commander the next turn:

| window | commander cast | wipe held | in reach of this switch |
|---|---|---|---|
| 8800200 r4 | Kynaios (+10.08) | Supreme Verdict (+6.54) | yes |
| 8800306 r9 | Aminatou (+4.75) | Austere Command (+4.11) | yes (also #8077) |
| 8800207 r8 | Kynaios (+7.58) | Blasphemous Act (+3.82) | no: below 4.0 |
| 8800206 r9 | Y'shtola (+4.84) | Austere Command (+2.77) | no: below 4.0 |

`heldSweepWorth` is 4.0 because of `judged-95e4b010-476-s1`. There, a
turn-3 Day of Judgment at +3.01 against four small creatures and full hands
was judged blind a wasted wipe, and casting the commander was the move. The
two windows below 4.0 sit in the same range. In each of them the wipe paid
off only because the opponents' boards grew the next turn, which the bot
can't price, so they stay open. An earlier version required only that the
sweep's own estimate be above zero, and it broke that position. It also read
the wipe's printed cost, so Blasphemous Act's {8}{R} charged bodies that the
plan casts after the Act. The kept version reads the price and cost of the
cast on offer.

Unit boards: `TestABodyIsNotCastIntoItsOwnCastableWipe` casts Supreme
Verdict over Kynaios with the switch on, and Kynaios with it off.
`TestAHeldWipeChargesABodyOnlyWhenItMatters` covers three boards where the
switch changes nothing: mana for both, a lone Bear, and the wipe not payable.
`TestTheWipeThatSavesItIsCast` (#6722) now turns this switch off as well as
`PlanSweepsPaidFirst`, because both cast Blasphemous Act before Kynaios.

## Replay of the audit deals, all seats on

This replay put the switch on in every seat, on develop `8c583e70d` (roll-up
81), against the same deals played on that develop with the switch off.

29 of the 32 games are the same: the same winner, on the same turn, with the
same number of decisions. The switch turned the top pick in 3 windows:

- **8800200, round 4, group-hug:** Supreme Verdict, where Kynaios had been
  cast (the issue's window).
- **8800201, rounds 5 and 6, esper-control:** Sheoldred was held for a turn,
  and then Wrath of God was cast over Consecrated Sphinx. The Wrath went
  first, and the game came out the same.

Three games changed:

- **8800200:** the winner went from jund-landfall to esper-control.
  group-hug, the seat the switch acted for, loses either way.
- **8800206:** the same winner (esper-control), on round 16 instead of 14.
- **8800207:** the winner went from esper-control to jund-landfall. No top
  pick changed there. The charge moved bodies down inside a turn plan that
  cast the wipe first.

So the games show one changed winner each way and no regression. The kept
reason is the decision itself.

## Head to head

Two seats had the switch on and two had it off, in both seatings, on branch
`8c583e70d`. Tables T1 and T2 were used, with seeds 8810100–107 and
8810200–207, for 16 deals and 32 games. A container restart cut the run
short, so T3 and T4 are left out.

| result | |
|---|---|
| switch on won | 17 / 32 (53.1%, Wilson 36.4–69.1) |
| deals the same policy won in both seatings | on 1, off 0; 15 split |
| stalls | 0 |

## Strength against the pin

`boteval strength --seeds 4` against the pin `7f9090ce8b6f`, develop
`8c583e70d` against the branch: identical game for game. Both won 16 / 24
(66.7%, 46.7–82.0), Elo +120, with pairs 5 / 1 / 6 and 0 stalls. The suite is
2602 / 2820 on both (pin 852), with 0 new misses.

## What the games can't show

The charge looks one turn ahead at most: the wipe must be castable now. A
wipe the bot means to cast next turn, after a land, does not charge the body.
