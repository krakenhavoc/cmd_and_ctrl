# A searched land's next-turn unlock for a tapped entry (#7184, S75)

`Config.SearchNextTurnAnyEntry` (see bot.md, the section above's
`Config.SearchColorsAhead`) came from a land audit of 16 all-heuristic
games. Seeds 187000–187007 used jund-landfall, simic-ramp, wubrg-dragons
and atraxa-superfriends; seeds 187100–187107 used boros-voltron,
golgari-reanimator, mardu-vampires and esper-control. In those games
Three Visits took a basic Forest over Overgrown Tomb (seed 187000, seat
3, turn 2), and Knight of the White Orchid took a Plains over Sacred
Foundry (seed 187106, seat 2, turn 6). Each of those lands enters tapped
for free and unlocks the same card next turn. Both windows replayed from
the decision logs now take the dual. `search_next_turn_test.go` pins the
first. Runs: `feat/bot-r11-lands8-1` plus the change, the same settings.

| run | seeds | games | result |
|---|---|---:|---|
| head to head, `heuristic` vs `heuristic-searchnextuntapped`, curated and wide | 188000–188011 | 120 | 61 / 59, 50.8% (42.0–59.6), Elo +6; deal pairs 1 / 0 / 59 split |
| `heuristic` vs `heuristic-pinned`, curated | 188100–188107 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 |
| `heuristic-searchnextuntapped` vs `heuristic-pinned`, same deals | 188100–188107 | 48 | 28 / 20, 58.3% (44.3–71.2), Elo +58 |

47 of the 48 pin games are the same game both ways. Strength suite: 1225
of 1436 on both. `judged-7d148c25-702-s1` (Underground Sea for Infernal
Grasp) still passes, because the bonus applies only while one more
untapped mana buys nothing this turn. A first version without that
condition lost it. The change is kept for the decisions it fixes; the
games do not tell it apart from noise.
