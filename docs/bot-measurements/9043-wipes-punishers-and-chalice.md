# Wipes, targets that hit back, and Chalice of the Void (#9043, #9044, #9045, #9047, #9055)

Five switches, each on in `DefaultConfig` and off in `BaselineConfig`:

| issue | switch | what it does |
|---|---|---|
| #9043 | `ActivatedSweepNetsBoard` | [an activated wipe at half of the whole wipe](../bot/9043-an-activated-wipe-at-half-of-the-whole-wipe.md) |
| #9055 | `RemovalStopsReadySweep` | [removal at an opponent's ready wipe](../bot/9055-removal-at-an-opponents-ready-wipe.md) |
| #9044 | `JoinSweepLifeLoss` | [a sweep's life and its drains are one loss](../bot/9044-a-sweeps-life-and-its-drains-are-one-loss.md) |
| #9045 | `PriceTargetPunishers` | [a target that hits back](../bot/9045-a-target-that-hits-back.md) |
| #9047 | `ReadsManaValueCounters` | [Chalice of the Void counters its own side too](../bot/9047-chalice-of-the-void-counters-its-own-side-too.md) |

## Positions

About 3,000 saved positions were decided with each switch on and off. Only the
recorded board of #9043, added here as `sweep-d437feb1-1288-s0`, changes. The
recorded board of #9044 is added as `sweep-bcf5a610-1690-s2` and changes with
its switch. Both labels come from the issues' game reports, not from a blind
judge. Positions recorded before #9045 and #9047 lack their declarations, so
those were added to the matching cards for the comparison.

The recorded turns of #9045 and #9047 are heuristic test windows, and each
switch changes its own. #9055 has no recorded board, only a unit test.

## Games

`boteval arena --rotate --lockstep --oracle-text --autopass`, each deal played
twice with the switches swapped between the seats. T2 is lcc-blood-rites,
mkc-deep-clue-sea, blc-peace-offering and otc-grand-larceny. T3 is
dsc-endless-punishment, m3c-tricky-terrain, lcc-explorers-of-the-deep and
mkc-revenant-recon. They are the decks of the recorded mistakes.

| switches | seeds | T2 on / off | T3 on / off | wins on / off | deals with the same winning deck |
|---|---|---:|---:|---:|---:|
| #9043, #9044, #9055 | 9043200–247, 9043300–347 | 48 / 48 | 47 / 49 | 95 / 97 | 95 of 96 |
| all five | 9045200–247, 9045300–347 | 48 / 48 | 49 / 47 | 97 / 95 | 93 of 96 |

So the games show no regression and no gain. These boards are rare, and the
games say little about what the switches are worth when one comes up.
