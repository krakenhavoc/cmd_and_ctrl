# The target cap keeps a lord ahead of the creatures it pumps (#9787, S75)

2026-12-28 UTC, develop `b0e0ebc8f`. Switch: `Config.LordAnthemTargetOrder`
(`heuristic/target_order.go`; off = `heuristic-without:LordAnthemTargetOrder`). On in
`DefaultConfig`, off in `BaselineConfig`. It needs `PriceLordAnthems`.

`Policy.TargetOrder` decides which candidate targets survive the enumerator's
expansion cap (`legal.Options.MaxExpansionPerSource`, 12). It ranked a permanent by
`boardValue` alone. A lord's anthem is in the removal price (`anthemLoss`, #7214) but
not in that order, so a small lord ranked below each creature it pumps and could be
left out of the move list. The policy can't pick a target it isn't offered. With the
switch, an opposing permanent's order adds `anthemLoss`: what its declared anthems
(`CardView.Anthems`) give the creatures they reach.

## The issue's window

judged121, `blc-animated-army, m3c-creative-energy, mono-blue-artifacts,
boros-voltron`, seed 12110103, round 6. The window is
`heuristic/testdata/9787-abrade-beside-stridehangar.json.gz`. The bot (`m3c-creative-energy`)
holds Abrade. An opponent has Stridehangar Automaton, a summoning-sick 1/4 whose anthem
pumps four Thopter tokens to 2/2. Abrade's twelve moves are split between its two modes.

| switch | destroy-artifact targets offered | Abrade goes at |
|---|---|---|
| off | five Thopters, Solemn Simulacrum | a Thopter (+4.73) |
| on | the Automaton first, then the Thopters | **Stridehangar Automaton (+10.24)** |

The "on" row is a lockstep replay of the judged game (seeds 12110100–12110103,
`--rotate`) on the branch, read from its decision log at the same window (seq 956).

## Games

Head to head: `heuristic` ×2 against `heuristic-without:LordAnthemTargetOrder` ×2,
`--lockstep --block-grace 0 --oracle-text`, turn budget 40. Every deal was played in
both seatings (on in chairs 0 and 2, then in chairs 1 and 3).

| table | seeds | switch on | same policy won both seatings | played identically |
|---|---|---|---|---|
| `blc-animated-army, m3c-creative-energy, mono-blue-artifacts, boros-voltron` | 12120100–115 | 16 / 32 | on 0, off 0, split 16 | 15 of 16 |
| `mkc-revenant-recon, m3c-creative-energy, blc-animated-army, m3c-eldrazi-incursion` | 12120300–315 | 16 / 32 | on 0, off 0, split 16 | 15 of 16 |
| **both** | | **32 / 64, 50.0% (Wilson 38.1–61.9%)** | split 32 | 30 of 32 |

There were 0 stalls. A lord the cap drops needs a removal spell whose offers are
split or crowded, so 30 deals never reach the switch, and the other 2 changed no
winner. The tables measure no regression, not a gain.

## Strength

`boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f`: develop
and the branch play the same 24 games, 14 / 24, 58.3% (38.8–75.5%), Elo +58. Pairs:
3 won both seatings by current, 1 by the pin, 8 split. The suite is 2794 / 2983 on
both, with 0 new misses. The head to head's 64 games and the strength run are in the
games tally on this branch.
