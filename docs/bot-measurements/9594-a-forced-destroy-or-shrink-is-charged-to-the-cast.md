# A forced destroy or shrink of the bot's own is charged to the cast (#9594, S75)

The charge sits under `Config.TeamTriggerLosses` (`forced_own_harm.go`) and has no switch
of its own: `config_*` was another lane's held file this round. The head to head below
used a temporary local switch (`ForcedOwnHarmCosts`, not on the branch) so that
`heuristic-without:` could turn just this change off.

**Head to head** (bot366, R206), on develop `615cb5c9d` (roll-up 183) plus this change:
`boteval strength --baseline heuristic-without:ForcedOwnHarmCosts --no-suite`, lockstep,
rotation, turn budget 60, each deal in both seatings. The wide tables hold
golgari-reanimator and the precon tables lcc-blood-rites, the decks with enters destroys
that aren't aimed only at opponents.

| tables | games | change on wins | share (95% CI) | deals won by one side in both seatings |
|---|---:|---:|---|---:|
| wide, seeds 1000–1007 | 32 | 16 | 50.0% (33.6–66.4) | 0 of 16 |
| precon, seeds 1000–1003 | 48 | 24 | 50.0% (36.4–63.6) | 0 of 24 |
| **all** | 80 | 40 | 50.0% (39.3–60.7) | 0 of 40 |

Every deal split: a mandatory enters destroy or shrink with no opposing target is rare in
these decks, so the games show no harm and can't show a gain.

**Against the pin.** `boteval strength --seeds 4`: 15 of 24 (62.5%, 42.7–78.8), the same
24 games as develop `615cb5c9d`. The suite is 2870 of 3055 with 0 new misses, the same as
develop.

**Kept** because it removes a clearly wrong decision (Nekrataal at +2.45 and Skinrender at
+3.25 cast to kill or shrink the bot's own creature) and nothing regresses.
