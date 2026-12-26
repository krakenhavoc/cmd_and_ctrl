# An untap that grows an artifact creature (#7627, S75)

`Config.UntapRowsNeedEffect` (`untap_up_to.go`, through `untapRowPicks` at
`UntapPicksSkipUntapped`'s call in `moves.go`; off =
`heuristic-without:UntapRowsNeedEffect`). On in `DefaultConfig`, off in
`BaselineConfig`. It reads the additive
`PurposeView.untap_grows_artifact_creature`
(`game.Purpose.UntapGrowsArtifactCreature`), declared with `untaps_targets` on
one row, Tezzeret, Cruel Captain's "0: Untap target artifact or creature. If
it's an artifact creature, put a +1/+1 counter on it." No card-text pattern
was added (#7519).

**What changes.** The 0 names one pick and adds no loyalty, so every pick kept
the flat activation price (+0.90) whatever it was: data69 (#7627) counted 37 of
40 activations that untapped an untapped permanent, often the bot's own Atraxa,
and once the 0 won a tie with the −3 tutor. With the switch an untapped pick is
dropped unless it is an artifact creature, which gains the counter, and a move
whose every pick is dropped is priced below passing, since it does nothing.
Off, the declared row is left exactly as on develop (`UntapPicksSkipUntapped`
does not touch it). `TestCruelCaptainDoesNotUntapAnUntappedAtraxa` is that
board; `TestUntapRowsNeedEffectKeepsOtherRows` guards Tezzeret the Seeker's +1
and an undeclared row.

| run | games | branch wins | share (95% CI) | pairs same (on/off) / split | suite |
|---|---:|---:|---|---|---|
| head to head vs `heuristic-without:UntapRowsNeedEffect`, `atraxa-superfriends, blc-squirreled-away, atraxa-superfriends, blc-family-matters` (each policy holds one Atraxa deck in each seating), seeds 1980100–115, both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40 | 32 | 16 | 50.0% (33.6–66.4%) | 2 (1/1) / 14 | — |
| `boteval strength --seeds 2` vs the pin, develop `de9ffbc72` | 12 | 6 | 50.0% (25.4–74.6%), Elo +0 | — | 2737 / 2931 |
| the same, the branch | 12 | 6 | 50.0% (25.4–74.6%), Elo +0, all 12 games the same winner on the same turn | — | 2737 / 2931, 0 new misses, the same 194 known misses |

**What the switch did in the games** (decision logs, mode `all`; the log's size
cap cut the later turns of most games, so these are the early and middle game):

| side | Tezzeret, Cruel Captain 0 activations | at a tapped pick | at an untapped artifact creature | at an untapped pick that gains nothing |
|---|---:|---:|---:|---:|
| off | 18 | 0 | 0 | 18 |
| on | 6 | 5 | 1 | 0 |

The games are noise: one walker's 0 rarely decides a game. The switch is kept
because it removes a clearly wrong decision, 18 times in 16 games, and changes
nothing else measured. It does not price the counter itself, so a tapped
artifact creature and a tapped Sol Ring are still worth the same; nor does it
make a walker's untap wait until after the cast or combat that taps something.
