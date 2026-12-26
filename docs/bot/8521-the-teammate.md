# The teammate (#8521)

At a Two-Headed Giant table ([ADR 0248](../decisions/0248-two-headed-giant-and-the-team-seam.md))
the free-for-all heuristic read its teammate as one more opponent. It attacked
the teammate, burned the teammate when the team was in reach, and pointed
removal at the teammate's best creature. It also left an attacker aimed at the
teammate unblocked, although the team's life is one total.

**`Config.TeamAware`** (`aiseat/heuristic/teams.go`; without it:
`heuristic-without:TeamAware`) reads each seat's `team` off the view. It changes
nothing at a table with no teams. A teammate is not an opponent (CR 102.3):

- **Opponents and threat.** `rankOpponents` (`st.opps`, `st.leader`) and the
  threat model (`AssessTable`) leave the teammate out, and so do the "each
  opponent" counts. Attack focus, races, lethal searches and punishers all work
  from those lists.
- **Attacks.** `withoutTeamAttackMoves` drops every attack at the teammate, its
  planeswalker, or a battle it protects (CR 310.9a's protector) before the
  heuristic decides anything, on every path, whatever the engine offers.
- **Targets.** `targetsValue` and `cardTargetValue` price the teammate and its
  permanents and spells as the bot's own. `giftsValue` prices damage at the
  teammate as damage at the bot. A harmful "choose a player" pick puts the
  teammate just above the bot. `ScoreEval` counts a teammate's
  `SeatEval.Strength` with the bot's, because the team wins and loses as one
  (CR 810.8a).
- **Blocks.** The team has one life total (CR 810.4, 810.9), and the defending
  team blocks as one (CR 805.10d). `atUs` treats an attacker at the teammate
  as one at the bot wherever the blocks read "attacking me".
  `defenderBlockers` counts a defender's teammate's untapped creatures among
  its blockers.

## Measuring it

`boteval arena --two-headed-giant` (`botarena.Config.TwoHeadedGiant`) sets the
engine's option and seats four. The first two `--seats` specs are one team and
the last two the other, in every game. `--rotate` swaps the teams' sides and the
chairs within each team, in a four-game cycle (`TeamOrder`,
`botarena/teams.go`).

Pressure is recorded. The report adds a team win table with Wilson intervals,
and **teammate fire**: the attacks, removals, damage and life loss one teammate
aimed at the other. A team-aware bot must show 0 attacks and 0 removals. Damage
and life loss can still come from a symmetric effect.

A head to head of `heuristic,heuristic,heuristic-without:TeamAware,heuristic-without:TeamAware`
is two seats with the switch against two without. Decks follow their spec, so
play each lineup twice, as `a,a,b,b` and as `b,b,a,a`, on the same seeds. The
numbers are on #8521.

## At an Archenemy table (#8582)

At an Archenemy table ([ADR 0231](../decisions/0231-archenemy-as-a-table-option.md))
the wire carries no `team`, and the heuristic played free-for-all: the
archenemy's two opponents attacked and burned each other nearly as hard as
the archenemy, which won 33 of 36 of data117's arena games.

**`Config.ArchenemyTeam`** (with `TeamAware`; `archenemyTeams` and
`tableTeams` in `teams.go`; without it: `heuristic-without:ArchenemyTeam`)
reads `GameView.archenemy` and plays the table as two teams: the archenemy
alone, and everyone else (owner answer Q4(b): a team member's only opponent is
the archenemy). A wire that carries `team` wins. Everything in the opponent
and target list above applies. The life and block rows don't: ADR 0231 §6
builds no shared life and no shared turns, so `st.sharedTeams` is false,
`atUs` reads only the bot, and `isActive`, `defenderBlockers` and
`beforeMyUntap` read only the bot's own seat (`shareTeam`). The archenemy
itself has no teammate and plays as before.

Until ADR 0231's engine team map (slice 2b) lands, the engine still offers an
attack at a teammate. `withoutTeamAttackMoves` drops it, except when every
offered move is one (an attack the rules require, such as a goaded creature's).

`boteval arena --archenemy 1 --rotate`
measures it. Chair 1 is the archenemy,
and the per-seat pressure in `games.jsonl` splits attacks and damage into
archenemy → others, others → archenemy and others → each other. The numbers
are on #8582.
