# Blocks that keep the monarch (#7226, S75)

`Config.BlockForCrown` (docs/bot.md, "A block that keeps the monarch or
the initiative") credits a block that stops an attacker at the bot while
it holds the monarch or the initiative with `Config.CrownCards` cards a
crown, when every other attacker that would connect can get a blocker of
its own. `heuristic-crownunguarded` is the switch off. The branch is
based on #7225's (`crownsHeld` and `CrownCards`).

**Unit tests.** `crown_block_test.go`: the monarch (or the initiative) on
36 chumps a lone 4/4 Elemental token with a Squirrel token, which it
passes with the switch off or with the monarch elsewhere; two attackers
against one blocker (seed 310013 turn 8) and a chump in front of a
trampler are unchanged; two attackers with a blocker each start the
blocks. Seed 310014's own window offered a 4/4 card for the token, which
`cardTradeCost` still prices below the crown at 36: it stays a pass.

**Games.** Develop `38a03a4e0` plus #7225's branch and the change,
2026-12-22 UTC, the same setup as #7225's measurement (its audit table is
described there).

| run | tables, seeds | games | result | paired |
|---|---|---:|---|---|
| head to head against `heuristic-crownunguarded` | the audit table, 340000–340023 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 3 / 0, 21 split |
| head to head against `heuristic-crownunguarded` | lcc precons, 360000–360015 | 32 | 17 / 15, 53.1% (36.4–69.1), Elo +22 | 1 / 0, 15 split |
| against the pin | curated, 350000–350007 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 | 5 / 2, 17 split; the same games as #7225's run |

The suite is unchanged: 1140 of 1308, no new miss. On the audit's 16
seeds the rule fired on 18 block decisions; the bot kept the monarch in
7 of the 54 combats it was attacked in (4 of 42 before) and the
initiative in 2 of 39 (2 of 28). Most crowns are still lost to more
attackers than blockers, where no block keeps them.
