# A late small body is no draw (#9162)

Switch: `Config.LateSmallBodies` (`late_small_body.go`). What it does is in
[docs/bot](../bot/9162-a-late-small-body-is-no-draw.md).

## Positions

About 2,960 saved positions were decided with the switch on and off. One
choice changes, and it says nothing about the rule:
`judged-a55be65c-2266-s3` was recorded before a surveil's cards carried their
ability rows, so Dogged Detective reads as a plain 2/1 there. Both choices are
accepted answers. In a live game the row is sent and the switch leaves the
Detective alone.

The reported turn (seed 24920003) was not replayed. The test puts Elvish
Mystic in the place of a rock on a judged board of turn 16.

## Games

`boteval arena --rotate --lockstep --oracle-text --autopass`, seeds
9162100–9162147, each deal played twice with the switch swapped between the
seats, on golgari-reanimator, m3c-graveyard-overdrive, dsc-death-toll and
mkc-revenant-recon.

| | switch on | switch off |
|---|---|---|
| wins, 96 games | 48 | 48 |

The same deck won both games of all 48 deals, and one deal ended two turns
apart. So the games show no regression and no gain.
