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

## The teammate's losses (data119, #8595, #8596, #8597)

**`Config.TeamLosses`** (`aiseat/heuristic/team_losses.go`; without it:
`heuristic-without:TeamLosses`) closes the pricing paths that TeamAware's
target pricing did not reach. Each of them still asked "is it the bot's own?"
of the controller alone. Data119's arena games on roll-up 121 caught:

- **Removal and damage at the teammate's permanents (#8595).** Lord Windgrace's
  −11 destroyed the teammate's Tezzeret and Teferi, Abrade killed the teammate's
  commander, and Reclamation Sage said yes to destroying the teammate's
  Treasure. `damageCardValue`, `pricedTargetsHarm`, `opponentsChoiceValue`,
  `castRemovesOwn` and `declineOwnLoss` now read the teammate's permanent as the
  bot's own. `legal`'s `fullestSets` (a bot-only option) puts a teammate and
  its cards on the seat's own side (CR 102.3), so the "opposing" fullest set is
  the other team's.
- **Player picks at the teammate (#8596).** A death drain picked the teammate as
  "the opponent closest to dead", which moves no life under the shared total
  (CR 810.9). Graveyard hate exiled the teammate's graveyard. Arc Trail's capped
  "creature and …" pairs all ended at the teammate, the top-ranked seat.
  `drainTargetValue` and `graveyardHateValue` price the teammate as the bot.
  `TargetOrder` ranks the teammate's seat just before the bot's (#6848's
  `OwnSeatLast`), and a removal's pick of the teammate's permanent after every
  opponent's (#7781).
- **An "each player sacrifices" enters edict (#8597).** Fleshbag Marauder took
  the teammate's only creature, its commander. `enterEdictValue` now charges
  the teammate's cheapest qualifying creature.

On the same seeds, all-heuristic 2HG tables went from 23 picks aimed to harm a
teammate in 16 games to none. The removals still counted as teammate fire come
from symmetric effects such as Supreme Verdict, Austere Command and Grave Pact,
which `ScoreEval` already prices with the teammate. Head to head the switch
moves no measurable number of games: 32 of 64, both seatings on the same deals.
Free-for-all play is unchanged. The numbers are on #8521.
