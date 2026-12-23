# A Fog creature against a lethal attack (#7172, S75)

**The window.** Spore Frog's row ("Sacrifice this creature: Prevent all
combat damage that would be dealt this turn") was held through a lethal
attack: survive1's seed 153500 (round 14) group-hug let Ephara's
Dispersal bounce it in the attacker's precombat main and died to 26
flying power at 26 life, and a unit board shows the same row held in the
declare blockers step with nothing on the stack and 14 unblocked at 10
life. `Config.FogBeforeRemoval` (`fog_removal.go`); the rule is in
[bot.md](../bot.md). `TestSporeFrogIsSacrificedUnderTheBounceBeforeALethalAttack`
and `TestSporeFrogIsSacrificedAgainstLethalOnceBlocksAreKnown` fail with
the switch off; six more tests pin the cases that keep today's price (an
attack far from lethal, blockers at home, creatures that can't attack,
after combat, an attack at another seat, a Fog already on the stack).

**Measured** on develop `a27a19a08` plus the change (the branch is rebased on `455ec7d47`, a test-only change); decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened;
lockstep, rotation, `BlockGrace` off, turn budget 60. group-hug is the
only arena deck with Spore Frog, so the head to head is on two of
survive1's tables that hold it.

| run | tables | seeds | games | result | deals won both seatings (on / off / split) |
|---|---|---|---:|---|---|
| head to head against `heuristic-nofogsave` | jund-landfall, mkc-deep-clue-sea, group-hug, dsc-death-toll | 163000–163015 | 32 | 15 / 32 | 0 / 1 / 15 |
| the same | mono-white-weenie, m3c-tricky-terrain, group-hug, dsc-endless-punishment | 163100–163115 | 32 | 16 / 32 | 0 / 0 / 16 |
| head to head, both tables | | | 64 | 31 / 64, 48.4% (36.6–60.4), Elo −11 | 0 / 1 / 31 |
| `boteval strength --seeds 8` against the pin | curated | 153700–153707 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 5 / 2 / 17 |
| strength suite | | | 1,233 positions | 1085 (develop 1085), the pin 489, no new miss | |

Against the pin all 48 games had the same winner on the same turn as
develop on the same seeds. Sixteen all-heuristic games on the two tables
with every decision logged offered the Frog's row 339 times; none was a
removal at the Frog, and no declare blockers window was lethal, so the
rule did not fire. The one deal the switch-off side won in both seatings
(163002) did not reach it either: the same deal went the other way in an
earlier run of the same pair, so it is run-to-run variance. The change is
kept because it removes a clearly wrong decision with no regression in
games or the suite.
