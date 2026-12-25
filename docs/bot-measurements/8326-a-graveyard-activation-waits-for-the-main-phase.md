# A graveyard card's activation waits for the main phase (#8326, data98)

data98 (#3615, round 11 A) played 24 all-heuristic four-seat precon games on
develop `7618cc77e` (roll-up 95 plus #8256): lockstep, rotation,
`--block-grace 0`, turn budget 40, 40 life, `--oracle-text`, `--pressure`,
`GOMAXPROCS=1`, decision log `all`, decks dealt from the `work/s82-cards` dump
(its 35 `reversible_card` printings flattened, art-series rows dropped,
doubled `X // X` names cut). Seeds are 9898000 + 100·t + 0…3, and every precon
sits at exactly one table:

- T1 `mkc-deep-clue-sea, blc-animated-army, lcc-ahoy-mateys, otc-grand-larceny`
- T2 `dsc-jump-scare, m3c-graveyard-overdrive, lcc-explorers-of-the-deep, mkc-revenant-recon`
- T3 `mkc-blame-game, mkc-deadly-disguise, blc-family-matters, m3c-creative-energy`
- T4 `otc-quick-draw, dsc-death-toll, m3c-tricky-terrain, lcc-blood-rites`
- T5 (Planechase) `blc-peace-offering, m3c-eldrazi-incursion, otc-most-wanted, otc-desert-bloom`
- T6 (Planechase) `blc-squirreled-away, dsc-miracle-worker, dsc-endless-punishment, lcc-veloci-ramp-tor`

**The miss.** Seed 9898102, heuristic0 (`lcc-ahoy-mateys`), its own upkeep in
round 13, at 3 life with six lands and Sol Ring untapped:

| move | price |
|---|---:|
| Cast Commit targeting Genesis Hydra (heuristic1's untapped 16/16) | +27.44 |
| Skeleton Crew (graveyard): {5}{B}: return this card to the battlefield tapped | +5.26 |

The main-phase gate set Commit aside, but nothing held the graveyard row, and
it left 2 mana. Commit was dead until the bot untapped, and the Hydra killed it
in heuristic1's next turn with Commit in hand. The bot returned Skeleton Crew
in its upkeep in rounds 9, 10, 12 and 13; in round 10 that also passed Commit
at Silent-Blade Oni (+11.88).

**The change.** `Config.WaitForMainFromGraveyard` (`waitmain_graveyard.go`'s
`graveyardPlayWaitsForMain`, read in `waitmain.go`'s `waitsForMain`; the
field is in `config_timing.go` after `WaitForMainFromHand`; off is
`heuristic-without:WaitForMainFromGraveyard`).

| run | result |
|---|---|
| unit tests (`waitmain_graveyard_test.go`, `waitmain_graveyard_internal_test.go`) | the graveyard row waits in the upkeep and the draw step with the switch on and is taken with it off. It is taken in the main phase, in the end step before the bot's turn, in an added upkeep with no main phase left, and when its label says it is only for the upkeep. The audit window passes on and takes Skeleton Crew off |
| strength suite | the window joins as `judged-25bc1c71-2225-s0` (accept: pass, or Commit at the Hydra; reject: Skeleton Crew). 2666 / 2871 on develop, 2667 / 2872 on the branch, 0 new misses |
| data98's T1 replayed on the branch (same settings) | 3 of 4 games identical. 9898102 now differs from round 9, where Skeleton Crew waits and the main phase casts Necromantic Selection (a wipe, +15.10). Same winner (`blc-animated-army`), 14 rounds instead of 17 |
| where it fires | only Skeleton Crew, in that one game of the 24 (4 upkeep windows) |
| head to head, two `heuristic` against two `heuristic-without:WaitForMainFromGraveyard`, `boteval strength --tables` with two `lcc-ahoy-mateys` lineups (with `mkc-deep-clue-sea, blc-animated-army, otc-grand-larceny` and with `dsc-death-toll, m3c-creative-energy, otc-quick-draw`), 16 deals each, both seatings, seeds 9898700–715, turn budget 40 | 32 / 64, 50.0% (Wilson 38.1–61.9), Elo +0. All 32 deals split, and each deck won the same games whichever side held it. 0 stalls |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f`, branch and develop `7618cc77e` | the same game for game (24 of 24): 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 5 (current 4, pin 1) / 7 split, 0 stalls |

The rows are rare, so the games can't separate the two sides. The change is
kept because it removes a clearly wrong decision and regresses nothing.
