# Every creature's death, and a counter doubling (#6595, S75)

Blood Artist, Falkenrath Noble and Syr Konrad fire on every creature's
death, not only the bot's, and now say so (`death_payoff_any_creature`).
With `Config.DeathsAnyCreature` such a drain's yield, and the life it
gains for Sanguine Bond's `life_gain` firings, also count the opponents'
creatures the bot expects to die: one a turn over its next two turns
while they have one. Bristly Bill, Spine Sower's "{3}{G}{G}: Double the
number of +1/+1 counters on each creature you control" declares
`doubles_team_counters`, and with `Config.PriceTeamCounters`
(`team_counters.go`) it is worth the counters it puts, each at a
creature's Power and Toughness weights, times the counter doublers the
bot controls, and less than passing with no counter to double
([ADR 0241's second amendment](../decisions/0241-how-often-a-trigger-fires.md#amendment-2026-12-16-every-creatures-death-and-a-counter-doubling)).
`heuristic-noengines6` seats today's heuristic with both off. The
measurement is in
[the measurement](../bot-measurements/6595-every-creatures-death-and-a-counter-doubling.md).
