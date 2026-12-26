# #8423: demonstrate's copy goes to the weakest opponent

**Switch:** `Config.PriceDemonstrateOpponent` (`server/internal/aiseat/heuristic/demonstrate_pick.go`),
on in `DefaultConfig`, off in `BaselineConfig` and in the arena's
`heuristic-without:PriceDemonstrateOpponent`. Measured on develop `c34b051fa`
(roll-up 107) by bot160 (round 11, A, R132).

## The change

"Demonstrate — choose an opponent to also copy the spell" (CR 702.144a) is an
option_pick whose options are the opponents, and it declares no
`control_purpose`, so no reader priced it. The first opponent offered got the
copy. A copy is a free spell for the seat that gets it, so it is a gift. With
the switch on, it goes to the weakest opponent by `SeatEval.Strength`, the
way `entryControllerValue` scores an entry_controller "benefit" (ADR 0102,
owner decision 6). Elda, Conjurer of Spectacle, Silverquill Lecturer,
Strixhaven's granted demonstrate and the Technique cards all ask this one
question. A prompt whose options name no player, and any other question,
keep the enumerator's first answer.

## Positions

`demonstrate_pick_test.go` uses data104's seed 10410201 round 8 (Fumigate
under Strixhaven), cut down. The options are offered in the order seat 2
(30 life, a Bear), seat 1 (29 life, three creatures), seat 3 (2 life, nothing).

| prompt | on | off |
|---|---|---|
| the Fumigate copy | seat 3 | seat 2 |
| options naming no player | seat 2 | seat 2 |
| another question ("choose an opponent") | seat 2 | seat 2 |

## Games

| measurement | result |
|---|---|
| arena, `--planechase --oracle-text --lockstep --rotate --block-grace 0`, turn budget 40, two seats on and two off, data104's P2 table `blc-squirreled-away, m3c-creative-energy, otc-grand-larceny, lcc-blood-rites`, seeds 16010000–015 | 16 games, 0 stalls; the prompt was never asked (Strixhaven wasn't drawn into a demonstrate cast) |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 15 / 24, 62.5% (42.7–78.8), Elo +89; the same 24 games as develop `c34b051fa` |
| strength suite | 2700 / 2906, 0 new misses, as on develop |

## What the games can't show

The prompt is rare. It needs a demonstrate card or Elda, or the Strixhaven
plane, and data104's 24 games had three of them, where only the Fumigate
pick would have changed. The change is kept because the first-offered pick
is arbitrary and the reader matches the recorded owner decision for a gift.
Strength is unchanged.
