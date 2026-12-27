# A swing whose blocked attackers drain the rest is lethal (#8668, judged106)

judged106 (#3615, round 11 A) found this while judging team attacks at
Two-Headed Giant tables. It isn't specific to teams.

**The window.** Seed 10600107 (boros-voltron + orzhov-aristocrats against
gruul-counters + izzet-spellslinger, `--two-headed-giant`). On turn 8 the orzhov
seat had Teysa Karlov, a Falkenrath Noble cast that turn and six 1/1 Vampire
tokens. Its team was on 29, and the other team was on 3 with nine untapped
blockers. It passed the attack, and passed again on turn 9 against 5. A blocked
Vampire dies, and its death drains 2: the Noble's trigger, doubled by Teysa. So
each Vampire either connects for 1 or drains 2, and the swing kills whatever the
blocks. The team won on turn 10 anyway.

**The change.** `Config.AttackDeathDrainKills` (`attack_death_drains.go`) adds
one more lower bound beside the trample and reflected-damage bounds, in
`unblockedPower` and `lethalCombatWith`. For each of the bot's attackers it
counts the lesser of the attacker's power and the drain its death sets off. An
attacker that some blocker could stop without dying counts nothing. The drain
is what the bot's own `death_payoff` rows take from the defender's life:
- Each-opponent loss and damage, for every opponent on that life. At 2HG that's
  both players, so the shared total loses both shares (CR 810.9).
- A target drain, when the defender is where `drainTargetValue` aims it.
- All of it times one plus the bot's `death_extra_triggers`.

The bound is 0 when any blocker has first strike, and also with a free
sacrifice outlet on the battlefield. With an outlet, `death_drain.go`'s
precombat drain line already counts every death, and it's the surer kill
(`TestTheOutletsOwnDeathEndsTheDrain`).

Every run used lockstep, rotation, `--block-grace 0`, turn budget 40 and
`--oracle-text`. Cards came from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened to their front face and its art-series
rows dropped.

| run | result |
|---|---|
| head to head, 2HG, `heuristic` ×2 against `heuristic-without:AttackDeathDrainKills` ×2, both team seatings on the same seeds: boros-voltron / orzhov-aristocrats / izzet-spellslinger / gruul-counters (10660000–015) and mono-black-aristocrats / orzhov-aristocrats / simic-ramp / esper-control (10660100–115) | **32 / 64, 50.0% (38.1–61.9%)**. No seed was won by the same policy in both seatings, and there were 0 stalls. |
| same-seed A/B, 2HG, all four seats with the switch on against all four off, seeds 10670000–015 (`GOMAXPROCS=1`) | the same 16 games: same winner, turn and life totals |
| the same, seeds 10600100–107 (the window's table, `GOMAXPROCS=1`) | 7 games the same. 10600107 is won on turn 8 instead of turn 10. |
| same-seed A/B, free-for-all, mono-black-aristocrats / orzhov-aristocrats / simic-ramp / esper-control, seeds 10680000–015 (`GOMAXPROCS=1`) | 14 of 16 games the same. In the other 2 the same seat wins: in 10680003 on turn 12 with the switch on and turn 11 with it off, and in 10680011 on the same turn with 2 less life. 0 stalls. |
| `boteval strength --tables curated --seeds 4 --parallel 1` against the pin `7f9090ce8b6f`, switch on | 14 / 24, 58.3% (38.8–75.5%), Elo +58 |
| the same, `--current heuristic-without:AttackDeathDrainKills` | 14 / 24, 58.3% (38.8–75.5%), Elo +58. 23 of the 24 games end the same way. The other (table 2, seed 1002) has the same winner, on turn 14 with the switch on and 17 with it off. |
| strength suite (2956 positions) | 2760 / 2956 on both (judged 2356 / 2552, every other area 100%), with 0 new misses |

**What the games can't show.** The board is rare: it needs death payoffs, a
board of small attackers and a defender who can only chump. So the games barely
move. The switch is kept because it removes a clearly wrong pass. In the logged
window that pass delayed a sure kill by two turns. The test is
`TestBlockedAttackersDrainTheKill`, in free-for-all and 2HG, and it fails with
the switch off. `TestADrainSwingNeedsBlocksThatKill` pins that a blocker able
to survive the block adds nothing.
