# An attacker goes at a seat it connects with (#6609, S75)

The attack price compares one attacker with one seat at a time. A
blocker the defender would not block with at a profit left the damage
at full value, and the threat scale and the focus bonus then sent a 3/1
into an untapped 4/3 Goreclaw while two other seats had no creature at
all. The defender gets the choice to trade, chump or take it; an open
seat gives it none. In the judged positions (#3615) that was 7 of 22
multiplayer windows, and in 42 all-heuristic games 335 of 1,642 attack
declarations went at a seat with an untapped creature while another
legal seat had none.

With `Config.AttackOpenSeats` (on, `attack_open_seat.go`), when an
attacker has a legal seat where nothing can block it (`couldBlock`, two
blockers for menace), its attacks at seats that can block it are not
considered, unless the whole swing kills that seat this turn
(`lethalPush`). The race and the attrition plan choose their own
defender and are unchanged. An attack a requirement owes (a Goblin
Rabblemaster's "attack each combat if able") with no pass on offer goes
at the seat the attack price likes best (`owedAttack`), not the first
one listed. `BaselineConfig()` turns it off; `heuristic-attackblocked`
seats today's heuristic with it off. The measurement is in
[the measurement](../bot-measurements/6609-attacks-at-an-open-seat.md).

**An owed attacker joins the kill (#7176).** With `Config.OwedJoinsKill`
(on), that owed attack goes first at a seat where the bot has already
declared attackers and the whole swing kills it (`killUnderway`). The
all-in trim leaves such a creature out of a kill that does not need it,
but it has to attack anyway, so it adds its damage and its attack
triggers as margin against the blocks. With no kill under way it is
priced as before. `heuristic-owedelsewhere` seats today's heuristic with
it off.

**A runaway leader (#6985).** On #3615 round 13's 3-seat tables the bot
spent its attack on a trailing seat, killing no one, while one opponent
ran away with the game: the leader won 75 of those 119 windows, against
26 of the 90 where the bot attacked it. The open-seat rule never priced
an attack at the leader, and the attrition plan ranked seats by speed
alone. With `Config.PressRunawayLeader` (on, `attack_runaway.go`), an
opponent whose board power is at least `RunawayLeaderPower` (10) and at
least max(2×, +8) the next opponent's, with two or more opponents left
and an attacker that none of its untapped blockers kills, is pressed:
that attacker's attack at it is priced even while another seat is open
(its threat scale then weighs against the trailing seat's), the attrition
plan goes at no other seat, and of two two-turn races that end as soon
the one at it is sent. A kill this turn or next keeps its priority.
`heuristic-nopressleader` seats today's heuristic with it off.

**Damage toward next turn's kill.** The attack price weighs a point of
damage by the seat's threat, never by how close it puts the seat to
dying. With three Goblins and Purphoros on board the bot sent a Goblin
at an open seat on 14 while another open seat sat on 7: three Goblins
put that seat on 4, and next turn the Goblins, Patron of the Arts and
one Purphoros pump connect for 4 past its two blockers. With
`Config.AttackTowardKill` (on, `attack_next_kill.go`), an attacker that
nothing at its seat can block earns `Config.NextKillBonus` (3.0), shared
by the part of the gap it closes, when the attacks still on offer can
bring that seat within the bot's reach next turn. The reach
(`nextSwing`) is every creature of the bot's, untapped and no longer
summoning sick, pumped by its cheapest team-pump row as many times as
its mana sources pay (at most three), into every creature the seat has.
A seat dies three ways, and each is a track: life (everything but
infect), poison (infect and toxic, against the poison it has left) and
each of the bot's commanders' damage (against what that commander has
left to deal it). The best track counts. A seat already in reach gets
nothing more, and the kill this turn is `lethalPush`'s.
`heuristic-nonextkill` turns it off.

**The race's seat.** The two-turn race went at the first seat in focus
order that races, so it swung into the focus's blockers while another
seat raced as soon with nothing in the way. With `Config.RaceBestSeat`
(on, `race.go`) every seat's race is ranked by the race's own
`swingKey` (the fewest turns to the kill, the fewest free kills given
away, the most damage the defender cannot avoid) and the best is sent,
the focus first on a tie. A race with attackers already declared at
its seat is finished, not split. `heuristic-racefocusfirst` turns it
off. `BaselineConfig()` turns both off.

**A race with something to spare (#6724).** A race counts the creatures
the defender has now, and the defender has a turn before the second swing.
A race is sturdy when it is still a kill without the damage of the bot's
biggest attacker (`race_sturdy.go`). With `Config.RaceSturdySeat` (on), of
two races that end as soon, the sturdy one is sent: The Ur-Dragon goes at
the seat on 12, not at the open seat on 35 with 2 to spare
(`judged-6574b032-1382-s1`). With `Config.RaceBeforeUltimate` (on), a sturdy
race at the last opponent goes before an attack that only delays its
planeswalker's ultimate, when that ultimate cannot be used on the turn
between (`judged-70a39372-2341-s3`). `BaselineConfig()` turns both off.

**Round 5's windows: free blocks, death triggers and the attrition
plan's seat.** Two judged windows (#3615 round 5) still sent an
attacker at a seat with blockers. Teysa Karlov 2/4 went at a seat whose
Sai 1/4 blocks her for free, priced +1.47: the damage that block saves
was priced at the defender's marginal life, almost nothing at 41, so
the attack kept nearly all its value and the focus bonus on top. And
Goreclaw's attrition line, which picks its own seat, went at the focus
seat into an untapped Adeline 4/4 while a seat with no creatures was
open to it (and Old Gnawbone's Treasures). Four switches, each on in
`DefaultConfig` and off in `BaselineConfig()`:

- `Config.AttackFreeBlocks` (`attack_blocks.go`): a blocker that lives
  through the block saves the defender the whole attack, so an attack a
  blocker stops for free is worth nothing, and one whose blocker kills
  the attacker and lives is worth minus the attacker. The seat's threat
  scale does not lift an attack the defender blocks.
  `heuristic-nofreeblocks` turns it off.
- `Config.AttackDeathTriggers` (`attack_blocks.go`): what the defender
  gains by killing an attacker is less what the bot's `death_payoff`
  rows pay for that death, times one plus its death-trigger doublers
  (Teysa Karlov). A row is priced by what it declares: cards drawn,
  life drained, life gained; an edict (a row that declares `remove`
  with no target, Butcher of Malakir) at each opponent's cheapest
  creatures; a row that declares none of these at `Config.DeathPayoff`.
  The attacker's own rows are left out, as a sacrificed payoff's are.
  With Butcher and Teysa out, no seat profits from killing Midnight
  Reaper, so it attacks. `heuristic-nodeathattacks` turns it off.
- `Config.AttackTokenTrades` (`attack_blocks.go`): a token the defender
  blocks with and loses costs it `TokenLossShare` of its body, as the
  bot's own token blocker does (#6611). Without it, the death triggers
  above sent Zulaport Cutthroat into a Soldier token.
  `heuristic-notokentrades` turns it off.
- `Config.AttritionOpenSeats` (`attack_open_seat.go`): the attrition
  plan tries first the seats where nothing can block any creature that
  could join its swing, the focus first among them, then the rest.
  `heuristic-attritionfocus` turns it off.

`heuristic-noround6attacks` turns all four and #6608's
`Config.FocusByDamage` off.
