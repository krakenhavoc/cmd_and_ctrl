# The emperor arms the general who needs it (#9792)

`Config.EmperorDeployByNeed` (`aiseat/heuristic/emperor_flank.go`). Off is
`heuristic-without:EmperorDeployByNeed`; it is off in `BaselineConfig`. It only
acts at an Emperor table, and only through `deployMove` (`emperor.go`).

## What was wrong

An emperor can't attack (CR 809.3c), so `deployMove` hands its strongest creature
to a general who has an opponent beside it (CR 804.2). Each creature has one deploy
move per general, and both have the same power. The `>` comparison kept the first
one listed, which is always seat 0 for team 1's emperor and seat 3 for team 2's.

judged122 played 18 all-heuristic Emperor games on develop `b0e0ebc8f`. The emperors
made **220 deploys: 96 to seat 0, 124 to seat 3, and none to seats 2 or 5.** The
unarmed general was the first player out in **12 of the 18 games**. The armed one
went first in 3, and both went in the same round in the other 3. Each time, the
emperor was left beside the opponent that had killed its general.

## The change

The creature `deployMove` picks still goes out. Now it goes to the general whose
opponents beside it control the most creature power, less the general's own
creature power (`flankNeed`). On a tie, the general on lower life gets it, and
after that the first one listed. Nothing else about the deploy changes: which
creature goes, its timing, and which seats can deploy.

Tests: `TestTheEmperorArmsTheGeneralUnderPressure` (it fails with the switch off),
`TestTheEmperorCountsTheGeneralsOwnBoard` and `TestTheEmperorArmsTheLowerLifeGeneralOnATie`.

## Games

Every table ran `boteval arena --emperor --rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text`, with `GOMAXPROCS=1`.

| run | tables | seeds | games | result |
|---|---|---|---:|---|
| judged (develop) | T1, T2, T3 | 122110100–105, 122120100–105, 122130100–105 | 18 | 220 deploys, none to seats 2 or 5. The unarmed general was out first in 12. 0 stalls |
| head to head, `heuristic` ×3 against `heuristic-without:EmperorDeployByNeed` ×3, both seatings | T1 | 91220000–011 | 24 | switch on 13 / 24 |
| the same | T2 | 91221000–011 | 24 | switch on 14 / 24 |
| **head to head, both tables** | | | **48** | **switch on 27 / 48, 56.2% (Wilson 42.3–69.3%)**. By deal: 4 won by the switch in both seatings, 1 by the old policy, 19 split. 0 stalls |
| replay of T3 on the branch | T3 | 122130100–105 | 6 | Deploys were 18 to seat 0 and 23 to seat 2 (team 1), and 23 to seat 3 and 30 to seat 5 (team 2). On develop they were 34 / 0 and 56 / 0. 4 of 6 games had the same winning team. 0 stalls |
| `boteval strength --tables curated --seeds 4` against the pin, branch and develop | curated | 1000–1003 | 2 × 24 | Both 14 / 24, 58.3% (38.8–75.5%), Elo +58, **the same 24 games**. These are four-seat tables, where the switch is inert |

The tables:

- T1: `dsc-endless-punishment, lcc-ahoy-mateys, m3c-creative-energy` against `otc-grand-larceny, mkc-deep-clue-sea, lcc-explorers-of-the-deep`.
- T2: `dsc-miracle-worker, m3c-tricky-terrain, otc-quick-draw` against `blc-peace-offering, otc-most-wanted, dsc-death-toll`.
- T3: `blc-animated-army, mkc-revenant-recon, lcc-veloci-ramp-tor` against `m3c-graveyard-overdrive, blc-squirreled-away, mkc-deadly-disguise`.

The decks come from the `work/s82-cards` dump. Its 35 `reversible_card`
printings were flattened, its art-series rows dropped, and its 27 doubled names cut.

Suite: 2794 / 2983 on both develop and the branch (judged 2380 / 2569), with 0 new
misses.

## Why it was kept

The head to head is inside noise (27 / 48). Deals won by the switch in both seatings
outnumber the old policy's 4 to 1. The decision it removes was plainly wrong: one
flank got every creature whatever the boards. The replay shows both generals
armed, and the strength games are unchanged.

## What the games can't show

A deploy reads only power on the board. It doesn't read evasion, blockers already
tapped, a general's hand, or which neighbour is the opposing emperor. When the
generals' needs are close, it can still arm the one that will hold anyway.
