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
