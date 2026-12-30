# A draw only Treasures pay for waits for the end step too (#9922, S75)

The fix sits under `Config.HoldDrawsForEndStep` (`eot_draws.go`) and has no switch of its
own: `config_*` was another lane's held file this round. The head to head below used a
temporary local switch (`EndStepDrawOneShotMana`, not on the branch) so that
`heuristic-without:` could turn just this change off.

**What changes.** The main-phase hold of a lone draw instant (#6593) pays the draw with
the bot's Treasures when its lands and rocks can't, so a Fact or Fiction only Treasures
pay waits for the end step before the bot's turn. Before, the hold read it as unpayable
and the bot cast it now (seed 28510103, round 12). #9911's stranded-answer check reads the
same units, so six Treasures with Aetherize in hand hold the draw too.

**Head to head** (bot366, R206), on develop `615cb5c9d` (roll-up 183) plus this change:
`boteval strength --baseline heuristic-without:EndStepDrawOneShotMana --no-suite`,
lockstep, rotation, turn budget 60, each deal in both seatings.

| tables | games | change on wins | share (95% CI) | deals won by one side in both seatings |
|---|---:|---:|---|---:|
| #9922's table (esper-control, izzet-spellslinger, mono-blue-artifacts, group-hug), seeds 1000–1023 | 48 | 24 | 50.0% (36.4–63.6) | 0 of 24 |
| curated, seeds 1000–1007 | 48 | 24 | 50.0% (36.4–63.6) | 0 of 24 |
| **all** | 96 | 48 | 50.0% (40.2–59.8) | 0 of 48 |

Every deal split. A draw instant that only Treasures can pay is rare, and on #9922's own
table #9911's check (on develop since roll-up 153) already holds most of these draws, so
the games show no harm and can't show a gain. bot294's earlier run on `fbb733bd6`, before
#9911, had one deal on #9922's table go to the change in both seatings.

**Against the pin.** `boteval strength --seeds 4`: 15 of 24 (62.5%, 42.7–78.8), the same
24 games as develop `615cb5c9d`. The suite is 2870 of 3055 with 0 new misses, the same as
develop.

**Kept** because it removes a clearly wrong decision (the draw cast now with an answer it
strands) and nothing regresses.
