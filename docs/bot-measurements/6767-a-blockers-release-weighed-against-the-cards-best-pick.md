# A blocker's release weighed against the card's best pick (#6767, S75)

`Config.BestPickBlockers` (`held_pick.go`'s `blockerSaved`, described in
[bot.md](../bot.md)). judged16's `99f7bbe5-587` (table T3, seed 81307): in its
own declare blockers step wubrg-dragons cast Mortify at a 0/2 Ornithopter
blocking its Dragon (+2.52), with Lyra Dawnbringer held (+12.58). The window
is not a suite position (judged16's decks for T3 are not recorded); the
unit tests pin the rule: `TestRemovalAtAHarmlessBlockerGoesAtTheBestPick`
(fails with the switch off), `TestRemovalAtABlockerThatKillsTheAttackerIsKept`
and `TestRemovalAtATramplersLethalBlockerIsKept`.

On develop after roll-ups 24 and 25, `PriceCombatDoom` (#7099) priced a
pick at any blocker the bot's attacker kills at nothing, so the bot passed
with Mortify in hand while a 1/2 deathtouch blocker traded with its 4/4,
and while a 0/2 soaked a trampler's lethal damage. The last two tests
failed on that. `Config.CombatDoomFreesAttackers` (`combat_doom.go`'s
`combatDoomedAtNothing`, off = `heuristic-doomblockers`) prices those
blockers as before; `TestCombatDoomSparesABlockerThatKillsTheAttacker`
pins it. The Drake kills judged16's 0/2 too, so combat doom already keeps
Mortify off it with either switch (the harmless-blocker test checks that).
The switch now decides a blocker that survives the combat, and the test
uses a 0/5 Wall for it.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, curated tables A–C, lockstep, rotation, turn budget
60, Wilson 95% intervals, no stalls, develop `a27a19a08` (roll-up 25) plus
both commits, 2026-12-22 UTC.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-blockerpick` | 147000–147023 | 144 | 74 / 144, 51.4% (43.3–59.4), Elo +10 | 2 current, 0 baseline, 70 split |
| head to head against `heuristic-doomblockers` | 147400–147423 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 | 0 current, 0 baseline, 72 split |
| `boteval strength` against the pin, this change | 147200–147207 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120 | 9 current, 1 pinned, 14 split |
| the same deals, develop `a27a19a08` | 147200–147207 | 48 | 32 / 16, 66.7% (52.5–78.3), Elo +120 | 9 current, 1 pinned, 14 split |
| strength suite | | 1233 positions | 1085, as develop (no new miss) | |

Against the pin every game has the same winner as develop, one of them a
turn sooner. The head to heads cannot tell the change from noise: the
windows are rare (a blocker picked in the bot's own combat). Both
switches are kept for the clearly wrong spend or pass they remove, with no
regression in games or the suite.
