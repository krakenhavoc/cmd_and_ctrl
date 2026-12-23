# #7331: a land on top priced by what it brings within reach (`LandOnTopByReach`)

**What changed.** `land_on_top.go`: the land a scry or a surveil would leave
on top (`drawValue`, `scry_value.go`) is wanted, at 1.5 × `ManaSource`, while
the bot's mana sources and the lands in its hand are short of `LandsWanted`,
or while a nonland card in hand is one or two mana short of them
(`landReach`). Otherwise it is a late land, 0.3 × `ManaSource`. Before, any
card in hand the sources could not cast made every land on top wanted, and
only the battlefield counted toward `LandsWanted`. On in `DefaultConfig`,
off in `BaselineConfig` and `heuristic-without:LandOnTopByReach`.

**The windows.** Both were kept by a second review and listed in
`known-misses.txt`; both pass now and leave it:

| position | the bot kept | now |
|---|---|---|
| `judged-7adec31c-825-s0` (judged39, seed 7390901, round 2, mkc-revenant-recon) | a Swamp on six lands with River of Tears and a ten-mana Ancient Stone Idol in hand | bins the Swamp, keeps Teval's Judgment |
| `judged-f26ce41e-1830-s2` (judged32, seed 612001, round 9, mkc-revenant-recon) | a Swamp beside Pile On at 9 life under Sheoldred | bins the Swamp, draws Pile On next |

`TestSurveilBinsALandThatBringsNothingWithinReach` fails with the switch
off. `TestSurveilKeepsTheLandACardLacks` guards an eight-drop on six lands
and a three-land board (kept), and three lands in hand on a four-land board
(binned). `TestAScryKeepsALandTheHandNeeds` (Craterhoof) now stands on six
Forests: on six Mountains it is three green pips short, which no Mountain on
top fixes, so it is binned there.

**Head to head**, `boteval strength --baseline heuristic-without:LandOnTopByReach`,
develop `a5a6f1cf6` plus the change, curated dump from `work/s82-cards` (35
`reversible_card` printings flattened), lockstep, rotation, turn budget 60,
seeds 7596000–7596015, both seatings, on the two surveil tables the windows
came from:

| table | games | with | without | share | 95% CI |
|---|---:|---:|---:|---:|---|
| mkc-revenant-recon, boros-voltron, jund-landfall, mono-blue-artifacts | 32 | 16 | 16 | 50.0% | 33.6–66.4% |
| blc-animated-army, dsc-miracle-worker, wubrg-dragons, atraxa-superfriends | 32 | 16 | 16 | 50.0% | 33.6–66.4% |
| **all** | 64 | 32 | 32 | 50.0% | 38.1–61.9% |

Pairs 0 / 0 / 32 split, 0 stalls; mean turns of a win 14.0 against 13.8.
No deal was won by the same side in both seatings: no regression, and no
strength change the games can show. The change removes a clearly wrong keep.

**Against the pin**, `boteval strength --seeds 8 --seed 7597000` (curated, 48
games), one binary on and off: 33 / 48 on both, 68.8% (54.7–80.1%), Elo +137,
pairs 10 / 1 / 13. All 48 games have the same winner on the same turn.

**Suite.** 2092 → 2094 / 2549 (pin 767); only the two positions change.

**What is left of #7331.** The surveil still prices a card binned by its
draw value alone. Its graveyard is worth nothing to it: a reanimation target
for Necromancy in hand (`judged-81a7b2eb-956-s1`), Charnel Serenade's own
return (`judged-a55be65c-2266-s3`), Mirko's free return
(`judged-ee4d0c2f-2194-s3`) and Case of the Shifting Visage's count
(`judged-45586775-1547-s1`). A late mana rock is not discounted
(`judged-79991f63-2604-s2`, and the Signet tie in `judged-6bf484b6-633-s1`).
Binning an answer for a drain point (`judged-1ae1fb6d-1552-s3`) is the
opposite direction.
