# An exile trigger is no destroy (#8196, S75)

`Config.ThreatReadsItemRemoval` (`item_beyond_destroy.go`; off =
`heuristic-without:ThreatReadsItemRemoval`). It was found by bot116's
commander-damage audit: 64 all-heuristic four-seat precon games on develop
`7a1829317` (roll-up 88), seeds 11600000–015 + 100·t, `--rotate --lockstep
--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, decision log `all`. The decks
came from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened.

## The windows

boros-voltron cast a free Flawless Maneuver (indestructible) in answer to
Bronzebeak Foragers' enters trigger, which exiles a nonland permanent per
opponent and had picked Aurelia. Aurelia was exiled anyway. Each game was
replayed alone, with its rotation's deck order, on the branch:

| seed, round | develop | branch |
|---|---|---|
| 11600006, r4 | Cast Flawless Maneuver (+6.48, "shield: saves my permanents from the stack") | Pass priority |
| 11600007, r5 | the same | Pass priority |
| 11600015, r4 | the same | Pass priority |

The Cryptic Command window (11600212, r5, bounce mode at Aurelia) is not
reached. A spell's card view on the stack carries no `modes`, so the mode's
`RemovesByBounce` can't be read there, and the replay still casts the shield.

## Head to head

Two `heuristic` seats against two `heuristic-without:ThreatReadsItemRemoval`,
both seatings of each deal, `--rotate --lockstep --block-grace 0`, turn
budget 40, `GOMAXPROCS=1`, develop `7a1829317`, seeds 11660000–015 and
11660100–115:

| table | games | switch on won | Wilson 95% | same policy won both seatings (on / off / split) |
|---|---:|---:|---|---|
| boros-voltron, otc-most-wanted, lcc-blood-rites, dsc-endless-punishment | 32 | 16 | 33.6–66.4% | 0 / 0 / 16 |
| boros-voltron, mkc-revenant-recon, otc-quick-draw, mono-green-stompy | 32 | 16 | 33.6–66.4% | 0 / 0 / 16 |
| total | 64 | 32 (50.0%) | 38.1–61.9% | 0 / 0 / 32 |

All 32 deals had the same winner on the same turn in both seatings, so the
switch never changed a game here. It fires rarely: it needs the trigger to
pick the bot's creature while an indestructible-only shield is in hand.

## Strength

`boteval strength --seeds 4` against the pin (`7f9090ce8b6f`), develop
`7a1829317` against the branch: identical game for game. Both are 16 / 24,
66.7% (46.7–82.0%), Elo +120, pairs 6 (5/1) / 6 split, 0 stalls. The suite is
2630 / 2848 on both, with 0 new misses.

Verdict: kept. It is noise in games and removes a clearly wrong decision
(a card spent for nothing) in 3 of 64 audit games.
