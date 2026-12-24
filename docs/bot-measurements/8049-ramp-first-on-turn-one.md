# Ramp first on turn 1, beside a turn-1 Sol Ring (#8049, S75)

`Config.RampFirstRoundOne` (`ramp_first_round_one.go`, one call in
`rampFirst`; off = `heuristic-without:RampFirstRoundOne`).

**The miss.** `rampFirst` (#6655, the owner's ruling of 2026-12-21 for turns 2
and 3) puts a mana rock ahead of a small creature, but not on round 1. There
the two are on offer together only beside fast mana. In bot82's audit (32
all-heuristic four-seat games on develop `bbb24f82a`), seed 8203004
(`dsc-death-toll, otc-desert-bloom, m3c-tricky-terrain, mardu-vampires`,
rotation), otc-desert-bloom played Command Tower and Sol Ring, then cast
Walking Ballista for X=1 (+1.28) over Mind Stone (+0.80) with a seven-drop in
hand. The other three turn-1 Sol Rings in the audit cast the second rock.

With the switch, `rampFirst` covers rounds 1 to 3. The issue states the owner
decision it extends.

**That window, played again** on the branch with the same seed, chairs and
rotation: "Cast Mind Stone, ramp first on turn 1, before Cast Walking Ballista
for X=1 (+0.80)". The unit test
`TestTurnOneSolRingCastsTheRockBeforeASmallCreature` shows the same, and with
the switch off it casts the creature.

**Head to head**, two seats each, both seatings, no rotation, lockstep,
`--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, `work/s82-cards` dump with
its 35 `reversible_card` printings flattened:

| table | seeds | games | switch on wins | Wilson 95% | deals won by one policy in both seatings |
|---|---|---:|---:|---|---|
| `dsc-death-toll, otc-desert-bloom, m3c-tricky-terrain, mardu-vampires` | 8049000–011 | 24 | 12 (50.0%) | 31.4–68.6 | none (12 split, same turn) |

No deal there had a turn-1 rock beside a small creature, so the games cannot
show it: the window needs fast mana on turn 1.

**Strength** (`boteval strength --seeds 4`, curated, against the pin): the
same as develop `bbb24f82a` game for game, 16 / 24 (66.7%, 46.7–82.0%),
Elo +120, pairs 6 (5/1) / 6. Suite 2566 / 2789 on both, with the same misses.

**Verdict.** It removes a clearly wrong turn-1 pick with no regression, so it
is kept.
