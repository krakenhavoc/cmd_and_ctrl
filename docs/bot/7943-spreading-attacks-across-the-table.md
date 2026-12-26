# Spreading attacks across the table (#7943, S75)

Every heuristic seat reads the board the same way, so in #8030's
measurement the seat with the fewest blockers drew every bot's attackers
in the same round: three bots, all at one seat, in 15–21% of the rounds
with four alive. The owner chose to spread them (2026-12-25).

`Config.SpreadAttacks` (`attack_spread.go`) reads, for each opponent, the
life it has lost since the bot's own last turn ended: its entry under the
bot's ID in `PlayerView.life_lost_since_turn_of` (the engine's
`Player.LifeLostSinceTurnOf`, kept beside #5652's
`CombatDamagedSinceLastTurn`). Every seat is read over the same span, the
bot's own round. A seat that lost more than the other opponents' average
is already under pressure:

- a point of ordinary damage there, and the focus bonus, is worth
  `SpreadWeight` (0.10) less for each point of that excess, down to
  `SpreadFloor` (0.25). The reason shows `(hit this round ×0.40)`.
- with `SpreadHardHit` (3) or more of excess the seat is no open door for
  #6609's open-seat rules, the attrition plan tries it last, and a race
  there is weighed a turn slower than one elsewhere.
- with `SpreadSkipsPlans` the race and attrition plans start no new line
  at it at all; a line already under way is finished.

A kill this turn is never discounted: the all-in push, a lethal attack and
a winning swing are priced as before. `heuristic-without:SpreadAttacks`
(or `heuristic-without:SpreadSkipsPlans`) plays without it, and
`BaselineConfig` leaves both off.

The first build read the defender's own "since your last turn", and that
backfired: the seat just after a dogpiled one had lost nothing since its
own turn, so it looked like the least hit and drew more. Measurements:
[`../bot-measurements/7943-spread-attacks.md`](../bot-measurements/7943-spread-attacks.md).
