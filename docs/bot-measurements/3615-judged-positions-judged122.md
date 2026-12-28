# judged122: Emperor tables judged (round 11, R179c)

18 all-heuristic Emperor games (ADR 0250, two teams of three) on develop
`b0e0ebc8f`. The seeds were 122110100–105, 122120100–105 and 122130100–105
(`--emperor --rotate --lockstep --block-grace 0 --pressure --decision-log
--decision-log-mode escalated --oracle-text`, turn budget 40, `GOMAXPROCS=1`).
The tables are in [9792](9792-the-emperor-arms-the-flank-that-needs-it.md).
There were 0 stalls, and every game ended with a team winning. Games ran 8 to 16
rounds. Team 2 won 12 of the 18.

I judged each emperor's and each general's decisions: deploys, attacks, blocks
at the emperor, removal targets, and effects limited by range.

| finding | evidence | outcome |
|---|---|---|
| **#9792**: every deploy goes to the same general (seat 0 or 3), so the other flank's general dies first and leaves the emperor open | 220 deploys, 0 to seats 2 or 5. The unarmed general was out first in 12 of 18, for example 122130102 round 8, 122130104 round 7 and 122120103 round 6 | fixed: `Config.EmperorDeployByNeed` |

Judged right, nothing filed:

- **Blocks at the emperor.** Emperors blocked only once a general had fallen and
  an opponent sat beside them. Those blocks were chumps to survive, gang blocks
  that killed the attacker, and blocks for a planeswalker.
- **Removal.** Emperor removal went at the strongest creature in range (Beast
  Within on Kalonian Hydra, Swords to Plowshares on Overseer of the Damned,
  Putrefy on Ulvenwald Hydra). No targeted removal went at a teammate: the
  pressure report counts 0 targeted removals at a teammate in all 18 games.
- **Teammate fire.** Every point of damage or life loss a general dealt its own
  emperor came from a symmetric effect in range. In 122130101 that was Rampaging
  Ferocidon's pings and Wakening Sun's Avatar's wipe. In each case the rules
  applied correctly (CR 801.10).
- **Deploying with Swiftfoot Boots.** The emperor equipped Boots to a new creature
  so that it could tap to deploy that turn, then moved the Boots on. That is sound
  play.
