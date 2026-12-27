# A spare blocker against several lethal attackers (#8700)

Switch: `Config.CrackBackSpare` (`crack_spare.go`). What it does is in
[docs/bot](../bot/8700-a-spare-blocker-against-several-lethal-attackers.md).

## Positions

All 2,958 positions of the suite were decided with the switch on and off. One
choice changes:

| position | off | on |
|---|---|---|
| `judged-1023ce24-1342-s0` | attacks heuristic1 with Kokusho (+2.75), a known miss | passes, which the label asks for |

The position leaves the known misses. It needs the attackers read as they
will be when they attack: Ouroboroid, Grumgully and Elvish Mystic are 9/9,
9/9 and 3/3 on the board, and 27, 27 and 21 power by the time they swing.

## Games

`boteval arena --rotate --lockstep --oracle-text --autopass`, seeds
8700100–8700147, two arms of 48 games with the switch swapped between the
seats, on otc-desert-bloom, lcc-explorers-of-the-deep, lcc-ahoy-mateys and
otc-most-wanted.

| | switch on | switch off |
|---|---|---|
| wins, 96 games | 48 | 48 |

47 of the 48 deals had the same winning deck, length and final life totals in
both arms. One deal had another winner. So the games show no regression and no
gain: the board the rule asks about is rare, and these games say little about
how much it is worth when it comes up.
