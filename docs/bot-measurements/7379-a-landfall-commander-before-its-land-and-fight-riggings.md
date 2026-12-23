# A landfall commander before its land, and Fight Rigging's counter to 7 (#7379, #7380, S75)

Two of judged36's dsc-jump-scare windows (seed 951908), now in the suite. Measured on develop `fcc5eb278` (roll-up 41) plus the change, lockstep, rotation, `BlockGrace` off, turn budget 60, decks from the `work/s82-cards` dump with its 35 `reversible_card` printings flattened. The window was recaptured by replaying its judged36 seed with decision logs (`boteval arena --decision-log`, then `boteval suite harvest`). The game id differs from judged36's, but the window is move for move the same. The frozen views carry the rows this change declares, as a live view does now.

- `judged-2f651eeb-520-s0` (judged36's `judged-ee4b6db0-520-s0`, round 4): Zimone, Mystery Unraveler goes before Island. Zimone's landfall row declares `LandfallPayoff` `tokens: 1`, and `Config.LandfallPayoffBestCast` (`landfall_first.go`; off = `heuristic-landbeforebestpayoff`) casts the best-priced cast first when the land makes no other hand card payable. `TestLandfallCommanderGoesBeforeTheLandItIsCastWith` fails with the switch off. `TestUndeclaredLandfallCommanderKeepsTheLandFirst` is the control. `TestLandfallManaPayoffFirstCountsItsOwnMana`'s back-out now turns both switches off: Lotus Cobra is also the best-priced cast.
- `judged-2f651eeb-987-s0` (judged36's `judged-ee4b6db0-987-s0`, round 6): Fight Rigging's counter goes on the 6/6 Fear of Sleep Paralysis, not Zimone 4/4. The row declares `Purpose.UnlocksAtPower` 7, and `Config.PowerUnlockPicks` (`power_unlock.go`; off = `heuristic-powerunlockflat`) prices the pick that reaches it as one card. `TestFightRiggingGrowsTheCreatureToSeven` fails with the switch off. `TestFightRiggingKeepsItsPickWhenSevenIsMet` is the control.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-landbeforebestpayoff` (#7379 alone), judged36's table 19 (dsc-jump-scare, mono-red-aggro, mkc-deadly-disguise, otc-desert-bloom) | 953000–953015 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0; pairs 0 / 0 / 16 split. Seed 951908 replayed both ways casts Zimone first only with the switch, and ends on the same turn |
| `boteval strength --seeds 8` against the pin, develop then the branch | 954000–954007 | 48 | 28 / 20 both, 58.3% (44.3–71.2), Elo +58; 46 games the same winner (44 on the same turn), 1 flip each way |
| the same on table 19 | 955000–955007 | 16 | 9 / 7 both; all 16 the same winner (13 on the same turn) |
| strength suite | | 1848 positions | 1579 on the branch against develop's 1577 on the same positions less the two new windows, the pin 604, no new miss |

The games cannot tell either change from noise. Both are kept because each removes a clearly wrong decision with no regression in the suite or the games.
