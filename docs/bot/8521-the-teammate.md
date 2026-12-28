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

## Playing with the teammate

**`Config.TeamCoordination`** (`aiseat/heuristic/teams_play.go`; without it:
`heuristic-without:TeamCoordination`) builds on `TeamAware`. It reads the table
as two teams under shared team turns (CR 805), not as four seats. It changes
nothing without a teammate.

- **Crack-back.** Both opponents attack in the same combat, as one attack (CR
  805.10a, 805.10b), and every point comes off the team's one life (CR 810.9).
  So the crack-back is one pooled swing, always at the bot's team, instead of a
  share of each opponent's swing. The defending team blocks together (CR
  805.10d), so the teammate's untapped creatures count as home blockers when the
  bot decides what to keep back, and they also lower the attack reserve.
- **The kill.** The all-in check counts the team's whole attack at the opposing
  team against their shared life (CR 805.10b): the bot's attackers, the
  teammate's declared attackers, and the teammate's creatures that can still
  join. Attackers already declared at either opponent count toward the next
  attacker's chance of getting through.
- **Poison.** A team loses at fifteen poison counters, not ten (CR 810.8d), and
  the teammates' counters are one count (CR 810.10).
- **"Each opponent loses N".** It takes 2N from the other team's one life, and
  that team is one kill (`Config.TeamEachLoss`, `team_each_loss.go`, #9573).
  `Config.TeamEachLossAtUs` reads the opponents' drains at the bot's team the
  same way. [What changed](../bot-measurements/9573-each-opponent-loss-at-a-team.md).
- **Focus.** Damage at either opponent is worth the same, so the threat scaling
  stops weighting one opponent over the other. Commander damage still counts per
  player (CR 903.10a), so a commander attacks the opponent it has already hit
  the most.
- **Removal.** A removal spell the teammate already has on the stack makes its
  target doomed (`stack_doom.go`, whoever cast it), so the bot does not spend a
  second removal spell on the same threat.
- **A person as the teammate.** The all-in check counts the teammate's
  creatures that haven't attacked yet only when the teammate is a bot
  (`PlayerView.is_bot`, or a bot standing in for an away player). A person
  may not follow the bot into an all-in, so their undeclared creatures are
  never counted (`mateJoins`, `team_race.go`). Their declared attackers are
  counted, since those are already in the attack.

## Racing as a team

**`Config.TeamRace`** (`aiseat/heuristic/team_race.go`; without it:
`heuristic-without:TeamRace`) builds on `TeamCoordination`. It applies the same
team reading to the two-turn race (`race.go`) and the attrition horizon
(`attrition.go`), which make most attack decisions. It changes nothing without
a teammate.

- **NOW.** The teammate's declared attackers at either opponent are part of the
  swing, and so are the bot's own attackers at the defender's teammate. All of
  them come off one shared life (CR 805.10b, 810.9) and meet one pool of the
  defending team's blockers (CR 805.10d).
- **NEXT.** The teammate's creatures are banked to attack again next turn only
  when the teammate is a bot (`mateJoins`). A person may hold back, so the race
  never rests on their next attack. The creatures NEXT runs into are the whole
  defending team's, not one seat's.
- **The crack-back.** A swing that kills the defender kills its teammate too
  (CR 810.8a), so neither of them cracks back. The teammate's untapped
  creatures stay home and block with the bot's.
- **Attrition.** An exchange takes the sure damage off both opponents' shared
  life. The edge test, the creatures that die and the board after the
  exchange are counted team against team.

## Measuring it

`boteval arena --two-headed-giant` (`botarena.Config.TwoHeadedGiant`) sets the
engine's option and seats four. The first two `--seats` specs are one team and
the last two the other, in every game. Every seat is marked a bot on the
wire (`SetBot`), as the lobby's bot seats are, so a bot counts on its
teammate as it would at a live table of bots. `--rotate` swaps the teams' sides and the
chairs within each team, in a four-game cycle (`TeamOrder`,
`botarena/teams.go`).

Pressure is recorded. The report adds a team win table with Wilson intervals,
and **teammate fire**: the attacks, removals, damage and life loss one teammate
aimed at the other. A team-aware bot must show 0 attacks and 0 removals. Damage
and life loss can still come from a symmetric effect.

The Play and contestant tables count a team's win as a win for both of its
seats and a loss for both of the other team's, against a null of 1/2 (#8598).
Pressure's `threat_leader` leaves the seat's teammate out, as `rankOpponents`
does.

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

## The team's turn, its draw step and its last chance (#9576, #9577, #9575)

Three switches, each `heuristic-without:<Switch>`:

- `Config.SharedTurnNext` (`shared_turn_next.go`): the team's next turn is the
  bot's (CR 805.4), so the second player of a team no longer expects an attack
  from its teammate before it untaps.
  [The windows and games](../bot-measurements/9576-the-teams-next-turn-is-the-bots.md).
- `Config.DrawPunishersCountTheStep` (`draw_step_loss.go`): an opposing draw
  punisher is read by every card of the coming draw step, a teammate's on the
  same life total among them. The bot's own extra cards count at every table.
  [Measurement](../bot-measurements/9577-every-card-of-the-draw-step.md).
- `Config.TeamLastChance` (`team_last_chance.go`): `DeadAnywayAttacks` and
  `DoomedKeepsNothing` read an opposing team as the one opponent left.
  [Measurement](../bot-measurements/9575-the-last-chance-against-a-team.md).

`Config.MateCombatRemoval` (#9574) counts a teammate's Labyrinth of Skophos on
the stack as the bot's own ([3615](3615-removal-the-stack-already-makes.md)).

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

- **Harmful counters and shrinks at the teammate's creature (#8620).** Bounty
  Board marked the teammate's commander, and the counter pays the other team
  when that creature dies. `lastingMarkValue`, `lastingShrinkValue`,
  `opposingShrinkValue` and a harm until end of turn in `temporaryEffectValue`
  now charge the teammate's creature as the bot's own.
  [The games](../bot-measurements/8620-harmful-counters-on-the-teammates-creature.md).

On the same seeds, all-heuristic 2HG tables went from 23 picks aimed to harm a
teammate in 16 games to none. The removals still counted as teammate fire come
from symmetric effects such as Supreme Verdict, Austere Command and Grave Pact,
which `ScoreEval` already prices with the teammate. Head to head the switch
moves no measurable number of games: 32 of 64, both seatings on the same deals.
Free-for-all play is unchanged. The numbers are on #8521.

## The teammate's pending destroy and goad rows (judged120, #9680, #9688)

judged120 played 64 all-heuristic 2HG games and judged their target picks. It
found two more places that read the table as free-for-all:

- **A teammate's reflexive destroy (#9680).** `Config.StackReadsReflexiveDestroy`
  (`stack_reflexive_destroy.go`). Grist, the Hunger Tide's −2 puts its "destroy
  target creature or planeswalker" on the stack as a reflexive trigger (CR
  603.12). Its stack item names no row: the row that declares it is the −2's
  `sacrifice_payoff`. `stackHarmTo` didn't read it, so the bot cast Generous
  Gift at the Ghalta its teammate's Grist was destroying. Now a triggered item
  that says `destroy target`, from a source with a sacrifice-payoff destroy, takes its
  pick, as #7831's enters and loyalty destroys already do. The same shape covers
  Ruthless Lawbringer, Cavalier of Night, Undercity Eliminator and Terror
  Ballista. It isn't team-only: any other seat's item counts.
- **Goad-only rows (#9688).** `Config.GoadRowsReadTeams` (`goad_rows_team.go`).
  #8731 kept goad and suspect *spell* picks off the teammate. #7627's row
  pricing (`goadPickValue`) never got that check, so Laurine, the Diversion
  sacrificed a Talisman to goad the teammate's Lamentation. With the switch on,
  a row's pick at the teammate's creature is worth nothing. The attack a goad
  turns away counts only when the creature's controller can attack someone off
  the bot's team (`attackableBy`). At 2HG that's never: the controller can
  attack only the bot's team, which has one life.

Each switch is off in `BaselineConfig` and in `heuristic-without:<name>`. The
numbers are in [the measurement](../bot-measurements/9680-9688-the-teammates-destroy-and-goad-rows.md).
