# A token copy that enters as a 0/0 (#7286, S75)

#3615's data28 round replayed its 648 deals on roll-up 32 and found 8 games
that roll-up 33 turned from today's bot to the pin. In one of them, mixed
55601 A turn 5, Satya, Aetherflux Genius's attack trigger copied Walking
Ballista over Cayth, Famed Mechanist. `Config.PriceTokenCopyPicks`
(#7216) prices a copy as the body without its counters. The Ballista's 1/1
is one +1/+1 counter, so its copy is a 0/0 that dies at once (CR 704.5f),
but it was still priced as a body (1.75). `Config.CopyPickSeesToughness`
(`copy_pick.go`) prices it at the flat `OwnPermanentTarget`, as a copy of a
legendary creature already is. `heuristic-copyzerobody` seats it off.
`TestCopyOfAZeroBodyIsWorthNothing` fails with the switch off.

Measured on develop `4c0cc390d` (roll-up 33), decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
lockstep, rotation, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-copyzerobody`, the M3C precon table and M7 (m3c-creative-energy holds Satya and Walking Ballista) | 286000–286015 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; every deal split |
| data28's 55601 A, branch against develop | 55601 | 1 | develop: the pin's esper-control at turn 16; branch: today's golgari-reanimator at turn 15, as on roll-up 32 |
| `boteval strength --seeds 8`, against the pin, branch and develop | 1000–1007 | 48 | 31 / 17 on both, 64.6% (50.4–76.6), Elo +104, pairs 8 / 1 / 15; all 48 the same winner on the same turn |

Strength suite: 1297 of 1514 on both, the pin 538, no new miss. The window
is rare, so the games can't tell the two apart. The change is kept because
it removes a clearly wrong price.

**`Config.ImpulsePickPlayable`** (`impulse_pick.go`, #7294;
`heuristic-impulsepickraw` turns it off, on `feat/bot-r11-picks5-1`) and
**`Config.PriceSwitchPicks`** (`switch_pick.go`, #7295;
`heuristic-switchpickflat`, same branch). Both found by judged29: Florian
exiled Demon of Fate's Design with two lands up over Sol Ring
(`judged-5ae88e3b-1762-s2`) and The Lord of Pain with every source tapped
over a land (`judged-d088ae78-1632-s0`); Inversion Behemoth switched its
own summoning-sick Ulalek and itself (`judged-ccb83300-643-s2`). Measured
on develop `543f0a039` plus the change, lockstep, rotation, `--block-grace
0`, turn budget 60, `work/s82-cards` dump with its 35 `reversible_card`
printings flattened; each deal in both seatings (two chairs with the
switch, two without).

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-impulsepickraw`: otc-most-wanted, dsc-endless-punishment (Florian), jund-landfall, lcc-blood-rites | 730000–730015 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0 | 0 / 0, 16 split |
| head to head against `heuristic-switchpickflat`: dsc-jump-scare, mono-red-aggro, esper-control, m3c-eldrazi-incursion (Inversion Behemoth) | 730100–730115 | 32 | 17 / 32, 53.1% (36.4–69.1), Elo +22 | 1 / 0, 15 split |
| `boteval strength --seeds 8` against the pin, with #7296's switch too | 731000–731007 | 48 | 32 / 48, 66.7% (52.5–78.3), Elo +120 | 9 / 1, 14 split |
| strength suite | | | 1321 / 1518 on develop and with the change (pin 545); no new miss | |

Judged29's table 10 held azorius-counters, whose Dragonlord Ojutai the
dump lacks, so esper-control took its chair. The games cannot tell
either switch apart; both are kept for the clearly wrong picks they
remove. `TestImpulsePickTakesTheCardItCanCast`,
`TestImpulsePickTakesALandWithEverythingTapped` and
`TestTheSwitchLeavesSickCreaturesAlone` fail with their switch off.

**`Config.DamageKillsWalker`** (`target_purpose.go`, #7296;
`heuristic-walkerkillnet` turns it off, on `feat/bot-r11-picks5-2`).
Found by judged29: a summoning-sick Walking Ballista with one counter
passed with Lord Windgrace on 1 loyalty (`judged-533c30aa-971-s0`). Same
harness as #7294 above.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-walkerkillnet`: group-hug, jund-landfall (Lord Windgrace), otc-quick-draw, dsc-jump-scare (Walking Ballista) | 730200–730215 | 32 | 16 / 32, 50.0% (33.6–66.4), Elo +0 | 0 / 0, 16 split |
| against the pin, and the suite | | | as for #7294 above (the three switches were measured together) | |

The games cannot tell the switch apart; it is kept for the clearly wrong
pass it removes. `TestABallistaPingKillsAOneLoyaltyCommanderWalker` fails
with it off.
