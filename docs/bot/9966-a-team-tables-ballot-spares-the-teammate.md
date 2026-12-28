# A team table's ballot spares the bot's teammate (#9966)

**`Config.VoteSparesTeammate`** (`aiseat/heuristic/vote_team.go`, the switch in
`config_choices.go`; without it: `heuristic-without:VoteSparesTeammate`). It
needs `TeamAware`, and does nothing at a table with no teams. The judged
window and the measurement are in
[../bot-measurements/3615-judged-positions-judged128.md](../bot-measurements/3615-judged-positions-judged128.md).

A ballot over players (Mob Verdict, `effects.VoteForPlayers`) carries two sets
of hints: what its controller wants (`for_controller`) and what an opponent of
the controller wants (`for_opponents`). `voteValue` (`vote.go`) read
`for_opponents` for every seat but the controller. That is right at a
free-for-all table, where every other seat is an opponent of the controller.
At a Two-Headed Giant or Emperor table it is wrong twice:

- **The controller's teammate** is not its opponent (CR 102.3). With the switch
  on, it reads `for_controller`.
- **The voter's own teammate.** Mob Verdict's `for_opponents` rated every
  opponent of the caster alike ("a vote on another opponent rather than on the
  caster"), and at a team table one of those is the voter's teammate. In
  judged128's seed 12810203, turn 6, both seats of the team facing the caster
  voted for each other. The third vote on heuristic1 put 6 damage on Gonti,
  Canny Acquisitor (5/5), which died. With the switch on, an option naming the
  bot's teammate, on a ballot the other team controls, is the bot's last
  choice (−0.5).

**The card.** Mob Verdict's `for_opponents` now gives the caster's teammate 1,
the same as another opponent of the caster: a vote there does nothing, which is
better for an opponent of the caster than the caster's card. At a free-for-all
table nobody is the caster's teammate, so no hint changed there.

**Prisoner's Dilemma** (`cards/pr/prisoners_dilemma.go`). Its hints (#9183)
told each opponent to snitch whenever two or more are asked, because at a
free-for-all table snitch never takes the 12. When every opponent asked is on
one team, they choose as one side. All silent costs each of them 4, the least of
any outcome. At a Two-Headed Giant table, with one life total (CR 810.9), one
snitch costs the team 12 and two cost it 16. So the hints swap there, as they do
for a lone opponent (`oneTeam`, `game.AreTeammates`). In judged128's seed
12810206, turn 10, a team at 16 life snitched twice and lost. On the branch the
same window chooses silence. This is card data and needs no switch.
