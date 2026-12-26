# Necromancy is kept when no graveyard holds a creature card (#8547, S75)

`Config.ChargeIdleReanimations` (`idle_return.go`'s `idleReanimationCost`,
read through `idleReturnCost`; off = `heuristic-without:ChargeIdleReanimations`).
On in `DefaultConfig`, off in `BaselineConfig`. The switch is in
`config_graveyard.go`.

**What changes.** A noncreature permanent whose value is its enters
reanimation (Necromancy) is charged its body and the card kept for later
when no graveyard it reads holds a creature card, so it is no longer cast
for the bare enchantment's +0.90.

| run | games | on wins | share (95% CI) | deals alike in both seatings | suite |
|---|---:|---:|---|---|---|
| head to head, two seats on vs two `heuristic-without:ChargeIdleReanimations`, both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40: a local Karador reanimator list (not committed, like #8528's), `mkc-revenant-recon`, `golgari-reanimator`, `m3c-graveyard-overdrive`, seeds 19600100–119 | 40 | 20 | 50.0% (35.2–64.8%) | 20 / 20 | — |
| `boteval strength --tables curated --seeds 8` vs the pin `7f9090ce8b6f`, develop `de9ffbc72` | 48 | 29 | 60.4% (46.3–73.0%), Elo +73 | — | 2737 / 2931 |
| the same, branch | 48 | 29 | 60.4% (46.3–73.0%), Elo +73 | — | 2737 / 2931, 0 new misses |

0 stalls and 0 draws. Every head-to-head deal ended the same way in both
seatings, and against the pin the branch played develop's 48 games. In
these deals Necromancy was cast 8 of 21 offers with the switch on and
off alike, so the charge changed no decision: the empty-graveyard window
didn't come up. The change is kept
because it removes a clearly wrong decision (a reanimation cast with
nothing to reanimate) and changes nothing else measured.

Tests (`aiseat/heuristic`, `idle_reanimation_test.go`):
`TestNecromancyWithEveryGraveyardEmptyIsKept` passes with the switch on and
casts with it off. `TestNecromancyOverAnOpponentsCreatureIsNotCharged`
keeps the #8238 cast over an opponent's Drana.
`enter_reanimate_any_test.go`'s empty-graveyard check now compares with
this switch off, because the bare price it pinned is what this charge
replaces.
