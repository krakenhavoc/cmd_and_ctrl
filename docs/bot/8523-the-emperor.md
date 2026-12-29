# The bot at an Emperor table (#8523, ADR 0250)

`Config.EmperorAware` (`aiseat/heuristic/emperor.go`; off is the arena's
`heuristic-without:EmperorAware`). It is inert at any table where no seat has a
limited range of influence.

## What it does

- **The emperor is the team (CR 809.5a–b).** Each emperor's `SeatEval` is marked
  `Emperor` (`withEmperors`), and its strength counts `EmperorWeight` (2) times in
  `ScoreEval`: the bot's own team's emperor on its side, the other team's against
  it. Its threat counts the same in `rankOpponents`, so the opposing emperor is the
  first focus whenever the engine lets the bot reach it.
- **The emperor arms a general (CR 809.3c, 804.2).** An emperor starts between its
  two generals, so it can't attack anyone. `deployMove` picks the deploy ability
  (`grant:rules/deploy-creatures:…`) for the bot's strongest creature, aimed at a
  teammate who has an opponent beside it. Any other deploy is dropped from the
  moves (`withoutDeployMoves`), with or without the switch, so the bot never passes
  a creature back and forth.
- **The deploy goes to the general who needs it (#9792; `Config.EmperorDeployByNeed`,
  `emperor_flank.go`).** Each creature has a deploy move per general, and
  `deployMove` used to keep the first one listed. So team 1's emperor armed only
  seat 0 and team 2's only seat 3. In judged122's 18 games, 220 deploys went to
  those two seats and none to seats 2 or 5. The unarmed general was the first
  player out in 12 of the games. Now the creature goes to the general whose
  opponents beside it bring the most creature power against its own board, with
  the lower life breaking a tie. Off is `heuristic-without:EmperorDeployByNeed`.
- **No shared life or turns (CR 809.7).** `st.sharedTeam` is false at an Emperor
  table. `TeamAware`'s reads that assume Two-Headed Giant's shared life and turns
  (an attacker at the teammate as one at the bot, the teammate's blockers, the
  teammate's turn as the bot's) are off there. The rest of `TeamAware` (a teammate
  is no opponent and is never attacked or targeted for harm) applies. `TeamCoordination` (`teams_play.go`) is Two-Headed Giant's alone.
- **It concedes as a team member (CR 809.5b, 809.3c; `concede.go`).** An emperor
  never concedes while a teammate is still in the game, because its loss is its
  team's. A seat is judged hopeless only if an opponent seated next to it has
  creatures, since that is the only opponent that can attack it.

- **A wipe is priced by its range (CR 801.10; `Config.EmperorSweepRange`,
  `emperor_range.go`).** A spell can't affect a permanent outside its
  controller's range, and the engine skips those (ADR 0250 §3). So a general's
  Wrath of God, at range 1, takes its own team's creatures and the one opposing
  general's beside it, and nothing else. The wipe's price (`sweepValueFor`)
  leaves out every permanent whose controller is outside the bot's range
  (`PlayerView.InRange`). Before, it counted the whole table, so the wipe looked
  as if it took all three opposing boards. Off is `heuristic-without:EmperorSweepRange`.

## Measuring it

```
boteval arena --emperor --rotate --lockstep --games 12 \
  --seats heuristic,heuristic,heuristic,heuristic-without:EmperorAware,heuristic-without:EmperorAware,heuristic-without:EmperorAware
```

Play a multiple of 6 games, so that `EmperorTeamOrder` puts each team on each side
and each spec in the emperor's chair equally often. Then rerun with the two
teams' specs swapped (`b,b,b,a,a,a`) on the same seeds. The report's "Emperor
teams" table is the result. Its Play table counts only games with a single
survivor, which an Emperor game rarely has. The numbers from the first run are on
#8523.

**Larger teams (CR 809.6, ADR 0250 §12).** Add `--emperor-team-size 4` (or 5) and
`--emperor-teams 2` (or 3, with teams of three), and list the specs in runs of the
team size: `a,a,a,a,b,b,b,b`. Play a multiple of size × teams games, so each spec
takes its team's emperor chair equally often. The "Emperor teams" table's
teammate fire also says how many removals at a teammate were targeted (a spell
or ability of the teammate's had targeted that permanent earlier in the turn).
The rest are sweepers and edicts that CR 801.10 lets reach a teammate in range.
