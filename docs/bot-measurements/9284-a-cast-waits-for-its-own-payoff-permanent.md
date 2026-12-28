# A cast waits for its own payoff permanent (#9284, S75)

`Config.CastWaitsForOwnPayoffSpell` (`own_payoff_spell.go`; off =
`heuristic-without:CastWaitsForOwnPayoffSpell`), measured by bot259 on develop
`6c1a0b8d3` with `boteval strength`, lockstep, turn budget 60, the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened. What it does:
[bot/9284-a-cast-waits-for-its-own-payoff-permanent.md](../bot/9284-a-cast-waits-for-its-own-payoff-permanent.md).

| run | games | on wins | share (95% CI) | deals |
|---|---:|---:|---|---|
| on vs off, curated, seeds 1000–1007 | 48 | 24 | 50.0% (36.4–63.6%), Elo +0 | all 24 split |
| on vs off: `azorius-counters, golgari-reanimator, izzet-spellslinger, selesnya-tokens` and `esper-control, izzet-spellslinger, azorius-counters, dimir-ninjas`, seeds 2591000–007 | 32 | 15 | 46.9% (30.9–63.6%), Elo −22 | 15 split, 1 won by off in both seatings |
| on vs the pin `7f9090ce8b6f`, curated, seeds 1000–1003 | 24 | 14 | 58.3% (38.8–75.5%), Elo +58 | on 3, pin 1, 8 split (the same as develop) |

Strength suite: 2769 of 2960, 0 new misses.

**How often it fires.** Each decision of the audit's 24 games (seeds 2590000–007,
2590100–107, 2590200–207, 6,591 decisions with something on the stack) was decided
again with the switch on and off. They differ in 5, each one a cast with only the
bot's own permanent spell on the stack, which that spell pays on:

| seed, turn | own spell on the stack | off casts | on |
|---|---|---|---|
| 2590005, 11 | Electrostatic Field | Abrade at Baleful Strix | waits, then casts |
| 2590107, 12 | Craterhoof Behemoth | Return of the Wildspeaker, non-Human +3/+3 | waits |
| 2590202, 8 | Kessig Flamebreather | Abrade at Cauldron of Essence | waits |
| 2590205, 11 | Firebrand Archer | Chaos Warp at Mirari's Wake | waits |
| 2590205, 11 | Electrostatic Field | Lightning Bolt at Cat Beast | waits |

**The one deal that didn't split** (second table, seed 2591005) was replayed with
`boteval arena --seed 2591004 --games 2 --rotate`, which reproduces both strength
games exactly. Both games first differ at the same decision. On turn 10,
izzet-spellslinger starts its lethal line, "Guttersnipe, then Abrade, then Mystic
Confluence". With Guttersnipe still on the stack, the switch-off seat casts Mystic
Confluence and Lightning Strike, which gets no Guttersnipe trigger from either. The
switch-on seat lets Guttersnipe resolve, casts Abrade and Confluence over it, and
takes heuristic0 out that turn. From there the two games are different games, and
the switch-off side's other chairs won both. The decision that changed is the one
the switch is for.

**What they can't show.** Five fires in 24 games, and one changed game in 80, is
too few to move a win rate. The unit tests hold the decisions
(`heuristic/own_payoff_spell_test.go`).
