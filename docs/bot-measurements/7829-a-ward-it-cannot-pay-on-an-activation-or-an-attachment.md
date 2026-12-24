# #7829: an activated ability aimed at a ward it can't pay, and a ward an Equipment grants

**Switches:** `Config.ActivateReadsWard` (`ward_activate.go`) and
`Config.WardReadsAttached` (`ward_targets.go`). Both are on in `DefaultConfig`
and off in `BaselineConfig`. Turn both off with
`heuristic-without:ActivateReadsWard+WardReadsAttached`.

**What changed.** `CastReadsWard` (#7275) declined a cast at a ward the bot
couldn't pay, and `PriceUnpaidWard` (#6896) dropped a trigger's pick like
that. An activated ability read neither, so it was aimed at the ward and lost
its cost: a counter, loyalty or a tap. Now it is declined below passing when
the ward can't be paid after the ability's own mana. A ward that an Equipment
or Aura grants (`effects.WardAttached`, 21 catalog cards) sits on the
attachment as a triggered `Ward {N}` row, and the host's view shows no ward.
`WardReadsAttached` reads that row, for casts, triggers and activations alike.

**Where it was found.** data68 played 64 all-heuristic four-seat games on
develop `4cb74a090` (roll-up 65), lockstep and rotated, on four precon tables
with seeds 680100–115, 680200–215, 680300–315 and 680400–415. A ward the bot
couldn't pay countered its own activation or trigger in 4 of them:
- Seed 680100, round 9: Walking Ballista pinged Winged Boots' Pteramander three
  times with every land tapped.
- Seed 680311, round 5: Garruk, Cursed Huntsman used −3 on Felix Five-Boots.
- Seeds 680111 and 680309: Patron of the Vein's and Lamentation's destroy
  triggers hit a creature in Winged Boots.

## Games

The games are a head to head against the same binary with both switches off,
both seatings of every deal, lockstep and rotated. Decks come from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| table | seeds | games | current wins | share (95% CI) | Elo | pairs (cur / base / split) |
|---|---|---:|---:|---|---:|---|
| `dsc-death-toll, lcc-ahoy-mateys, m3c-creative-energy, otc-quick-draw` | 680100–680115 | 32 | 16 | 50.0% (33.6–66.4) | 0 | 0 / 0 / 16 |
| `dsc-miracle-worker, lcc-blood-rites, otc-grand-larceny, blc-squirreled-away` | 680300–680315 | 32 | 16 | 50.0% (33.6–66.4) | 0 | 0 / 0 / 16 |
| **all** | | 64 | 32 | 50.0% (38.1–61.9) | 0 | 0 / 0 / 32 |

The same deck won every deal on the same turn in both seatings. In seed 680100,
replayed with the change, the Ballista keeps its four counters through the ward
("activate declined: its target's ward would counter it") and spends them in
declare blockers as lethal pings at a player. The game ends the same way by a
better line. The window comes up only where a ward meets a bot with too little
mana, so 64 games can't show a strength change. What the change removes is a
decision that is wrong every time.

**Against the pin.** `boteval strength --seeds 8` on the curated tables, develop
and the branch: 31 / 48, 64.6% (50.4–76.6%), Elo +104, pairs 11 / 4 / 9 on both.
All 48 games had the same winner on the same turn. The suite is 2365 / 2754 on
both (pin 821), with no new miss.

**Tests.** `ward_activate_test.go`:
- the unbooted Pteramander is pinged, so the board wants the ping;
- in Winged Boots the Ballista passes, and it pings with either switch off;
- Pongify at a creature in Winged Boots waits with four lands, is cast with
  five, and is cast with four when `WardReadsAttached` is off.
