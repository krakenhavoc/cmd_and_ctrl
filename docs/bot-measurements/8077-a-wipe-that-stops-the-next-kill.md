# A wipe at low life that stops the next lethal attack (#8077)

`Config.SweepStopsNextKill` (`sweep_stops_kill.go`; off =
`heuristic-without:SweepStopsNextKill`). At `Weights.DangerLife` or less, a
cast sweep gains `LethalBonus` when the creatures it removes whole make the
first lethal attack to come, in turn order, no longer lethal. It reuses
#7500's `stopsNextKill`, which now leaves out of the bot's blockers the
bot's own creatures in `gone`. A trigger's pick never puts one there.

## The windows (bot88 audit, develop `99ec60b66`)

The audit played 32 all-heuristic four-seat games: lockstep, rotation,
`--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, decision log `all`, and the
`work/s82-cards` dump with its `reversible_card` printings flattened.

| table | seeds |
|---|---|
| T1 `esper-control, mardu-vampires, golgari-reanimator, selesnya-tokens` | 8800100–107 |
| T2 `esper-control, jund-landfall, group-hug, dimir-ninjas` | 8800200–207 |
| T3 `lcc-veloci-ramp-tor, dsc-miracle-worker, mkc-revenant-recon, dsc-endless-punishment` | 8800300–307 |
| T4 `mardu-vampires, atraxa-superfriends, gruul-counters, orzhov-aristocrats` | 8800400–407 |

- **8800306, round 9:** at 1 life against a 7/5 Demon, the bot cast its
  commander (+4.75) over Austere Command's two creature modes (+4.11). It
  cast the wipe a turn later and lost.
- **8800200, round 8:** at 7 life against 8 power, the bot cast Loran of the
  Third Path (+4.29) over Day of Judgment (+2.91) and chumped with Loran the
  next turn.

Unit boards: `TestAWipeAtLowLifeStopsTheNextLethalAttack` casts Wrath of God
with the switch on and the commander with it off.
`TestAWipeStopsKillOnlyWhenItMatters` covers 30 life, an indestructible
attacker, and a wall that already blocks the attack. The switch changes
nothing in any of the three.

## Replay of the audit deals, all seats on

This replay put the switch on in every seat, on the same 32 deals and
the same develop. It fired in 4 windows:

| seed, round, seat | life | wipe cast | before |
|---|---:|---|---|
| 8800306, 9, s3 (dsc-miracle-worker) | 1 | Austere Command, both creature modes (+30.91 plan) | Aminatou |
| 8800200, 8, s0 (esper-control) | 7 | Day of Judgment (+27.91) | Loran of the Third Path |
| 8800203, 8, s0 (jund-landfall) | 6 | Blasphemous Act (+30.46) | the same Act, cast after Valakut Exploration |
| 8800303, 13, s2 (dsc-endless-punishment) | 2 | Chandra's Ignition (+57.45 plan) | the same Ignition |

31 of the 32 games are the same: the same winner, on the same turn, with the
same number of decisions. 8800306 changed: the dsc-miracle-worker seat that
lost on round 17 now wins on round 12. In 8800200 the winner is the same
(jund-landfall), and the game ends on round 10 instead of 14.

## Head to head

Two seats had the switch on and two had it off, in both seatings: the same
seeded deals with the chairs swapped. Tables T1–T3 and the same settings were
used, with seeds 8810100–107, 8810200–207 and 8810300–307, for 24 deals and
48 games. A container restart cut the run short, so T4 is left out. T1 and
the first T3 seating ran on develop `99ec60b66`. T2 and the second T3 seating
ran on the branch rebased onto `8c583e70d`. The switch's code is the same on
both.

| result | |
|---|---|
| switch on won | 25 / 48 (52.1%, Wilson 38.3–65.5) |
| deals the same policy won in both seatings | on 1, off 0; 23 split |
| stalls | 0 |

Every deal was won by the same chair in both seatings. A low-life window with
a castable wipe is rare, so head to head can't show the change. The replay
above shows it.

## Strength against the pin

`boteval strength --seeds 4` (curated tables, the flattened dump) against
the pin `7f9090ce8b6f`. It compares develop `8c583e70d` (roll-up 81) with
this branch rebased onto it.

| | develop | branch |
|---|---|---|
| games | 16 / 24 (66.7%, 46.7–82.0), Elo +120 | the same 24 games, move for move |
| pairs (current / baseline / split) | 5 / 1 / 6 | 5 / 1 / 6 |
| stalls | 0 | 0 |
| suite | 2602 / 2820 (pin 852) | 2602 / 2820, 0 new misses |

The first version gave the bonus to wipes that kill the bot through their own
cost, and broke two judged positions: `judged-94e1dc0d-1987-s0`, Wrath of God
in front of Syr Konrad at 8 life, and `judged-f7c3a541-1604-s1`, Toxic Deluge
for 7 beside Cauldron of Essence. It also read the attack as lethal after its
own blockers were wiped (`do-not-wrath-your-winning-board`). The kept version
gives no bonus to a wipe that costs the bot life. It also checks that the
attack is lethal against today's blockers, and not lethal against what is
left after the wipe. The replay above is of the kept version.

## What the games can't show

The bonus is the same `LethalBonus` a stun or destroy trigger gets. It doesn't
compare the wipe with a targeted removal spell that would also stop the
attack. In the four windows where it fired, no such spell was on offer.
